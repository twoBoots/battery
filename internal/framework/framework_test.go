package framework

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestListTemplates(t *testing.T) {
	templates := ListTemplates()
	if len(templates) == 0 {
		t.Fatalf("expected embedded templates to be listed, got empty slice")
	}

	foundRFC := false
	foundReview := false
	foundBatteryDoc := false

	for _, tmpl := range templates {
		if tmpl.Name == "skills/cooper-rfc" {
			foundRFC = true
		}
		if tmpl.Name == "skills/cooper-review" {
			foundReview = true
		}
		if tmpl.Name == "docs/BATTERY.md" {
			foundBatteryDoc = true
		}
	}

	if !foundRFC {
		t.Errorf("expected template 'skills/cooper-rfc' in ListTemplates")
	}
	if !foundReview {
		t.Errorf("expected template 'skills/cooper-review' in ListTemplates")
	}
	if !foundBatteryDoc {
		t.Errorf("expected template 'docs/BATTERY.md' in ListTemplates")
	}
}

func TestGetTemplate(t *testing.T) {
	t.Run("valid template", func(t *testing.T) {
		content, err := GetTemplate("skills/cooper-rfc")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(content, "cooper-rfc") {
			t.Errorf("expected content to contain 'cooper-rfc', got %q", content)
		}
	})

	t.Run("invalid template", func(t *testing.T) {
		_, err := GetTemplate("non-existent-template")
		if err == nil {
			t.Fatalf("expected error for non-existent template, got nil")
		}
	})
}

func TestInspectFrameworkStatus(t *testing.T) {
	tmpDir := t.TempDir()

	// 1. Initially empty directory -> all templates should be missing
	rep, err := InspectFrameworkStatus(tmpDir, "", "1.3.0")
	if err != nil {
		t.Fatalf("InspectFrameworkStatus failed: %v", err)
	}

	if rep.CLIVersion != "1.3.0" {
		t.Errorf("expected CLIVersion '1.3.0', got %q", rep.CLIVersion)
	}
	if rep.UpToDate {
		t.Errorf("expected UpToDate to be false for empty directory")
	}
	if !rep.UpdateAvailable {
		t.Errorf("expected UpdateAvailable to be true when templates are missing")
	}

	hasMissing := false
	for _, f := range rep.Files {
		if f.Status == StatusMissing {
			hasMissing = true
			break
		}
	}
	if !hasMissing {
		t.Errorf("expected some files to be missing in empty dir")
	}

	// 2. Populate some files with exact upstream content
	rfcContent, _ := GetTemplate("skills/cooper-rfc")
	rfcPath := filepath.Join(tmpDir, ".agents", "skills", "cooper-rfc", "SKILL.md")
	_ = os.MkdirAll(filepath.Dir(rfcPath), 0755)
	_ = os.WriteFile(rfcPath, []byte(rfcContent), 0644)

	// Populate a customized file
	reviewPath := filepath.Join(tmpDir, ".agents", "skills", "cooper-review", "SKILL.md")
	_ = os.MkdirAll(filepath.Dir(reviewPath), 0755)
	_ = os.WriteFile(reviewPath, []byte("# Custom team review skill with extra steps\n"), 0644)

	rep2, err := InspectFrameworkStatus(tmpDir, "", "1.3.0")
	if err != nil {
		t.Fatalf("InspectFrameworkStatus failed: %v", err)
	}

	var rfcStatus, reviewStatus *FileStatus
	for i := range rep2.Files {
		f := &rep2.Files[i]
		if f.TemplateName == "skills/cooper-rfc" {
			rfcStatus = f
		}
		if f.TemplateName == "skills/cooper-review" {
			reviewStatus = f
		}
	}

	if rfcStatus == nil || rfcStatus.Status != StatusUpToDate {
		t.Errorf("expected cooper-rfc to be UpToDate, got %+v", rfcStatus)
	}

	if reviewStatus == nil || reviewStatus.Status != StatusCustomizedLocally {
		t.Errorf("expected cooper-review to be CustomizedLocally, got %+v", reviewStatus)
	}
	if reviewStatus != nil && !reviewStatus.HasLocalModifications {
		t.Errorf("expected cooper-review HasLocalModifications to be true")
	}

	// 3. Test relative barrel path
	barrelDir := filepath.Join(tmpDir, "barrels", "auth")
	_ = os.MkdirAll(barrelDir, 0755)
	barrelRep, err := InspectFrameworkStatus(tmpDir, filepath.Join("barrels", "auth"), "1.3.0")
	if err != nil {
		t.Fatalf("InspectFrameworkStatus on barrel failed: %v", err)
	}
	if barrelRep.Target != filepath.Join("barrels", "auth") {
		t.Errorf("expected target %q, got %q", filepath.Join("barrels", "auth"), barrelRep.Target)
	}

	// 4. Test fully up to date workspace
	allUpToDateDir := t.TempDir()
	for _, tmpl := range ListTemplates() {
		content, _ := GetTemplate(tmpl.Name)
		targetFile := filepath.Join(allUpToDateDir, tmpl.TargetPath)
		_ = os.MkdirAll(filepath.Dir(targetFile), 0755)
		_ = os.WriteFile(targetFile, []byte(content), 0644)
	}

	allRep, err := InspectFrameworkStatus(allUpToDateDir, "", "1.3.0")
	if err != nil {
		t.Fatalf("InspectFrameworkStatus failed: %v", err)
	}
	if !allRep.UpToDate {
		t.Errorf("expected UpToDate to be true for fully populated dir")
	}
	if allRep.UpdateAvailable {
		t.Errorf("expected UpdateAvailable to be false for fully up-to-date dir")
	}
}

// TestFramework_NoFabricatedAttestationTemplates guards against pre-filled
// checkpoint attestation templates in embedded templates and installed skills,
// enforcing Cooper v1.2.0 specification requirements.
func TestFramework_NoFabricatedAttestationTemplates(t *testing.T) {
	forbidden := []string{
		"Automated Tests: PASSED",
		"Manual Verification: APPROVED by user",
	}

	for _, tmpl := range ListTemplates() {
		content, err := GetTemplate(tmpl.Name)
		if err != nil {
			t.Fatalf("failed to get template %s: %v", tmpl.Name, err)
		}
		for _, needle := range forbidden {
			if strings.Contains(content, needle) {
				t.Errorf("embedded template %s contains pre-filled verification attestation %q", tmpl.Name, needle)
			}
		}
	}
}

// TestFramework_HeadingHierarchy guards against sub-numbered H2 headings (e.g. '## 6.2')
// ensuring heading levels follow Cooper's '## N.' and '### N.M' hierarchy.
func TestFramework_HeadingHierarchy(t *testing.T) {
	for _, tmpl := range ListTemplates() {
		if !strings.HasPrefix(tmpl.Name, "skills/") {
			continue
		}
		content, err := GetTemplate(tmpl.Name)
		if err != nil {
			t.Fatalf("failed to get template %s: %v", tmpl.Name, err)
		}
		lines := strings.Split(content, "\n")
		for lineNum, line := range lines {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "## ") {
				rest := strings.TrimPrefix(trimmed, "## ")
				if len(rest) >= 4 && rest[0] >= '0' && rest[0] <= '9' && rest[1] == '.' && rest[2] >= '0' && rest[2] <= '9' {
					t.Errorf("template %s has sub-numbered heading at H2 level on line %d: %q (expected H3 '###')",
						tmpl.Name, lineNum+1, trimmed)
				}
			}
		}
	}
}

// TestFramework_SkillsParityWithInstalled asserts that all skills in the canonical
// embedded catalog match their counterparts in .agents/skills/.
func TestFramework_SkillsParityWithInstalled(t *testing.T) {
	workspaceRoot := filepath.Join("..", "..")
	for _, tmpl := range ListTemplates() {
		if !strings.HasPrefix(tmpl.Name, "skills/") {
			continue
		}
		embeddedContent, err := GetTemplate(tmpl.Name)
		if err != nil {
			t.Fatalf("failed to read embedded template %s: %v", tmpl.Name, err)
		}

		installedPath := filepath.Join(workspaceRoot, tmpl.TargetPath)
		installedData, err := os.ReadFile(installedPath)
		if err != nil {
			t.Errorf("failed to read installed skill at %s: %v", installedPath, err)
			continue
		}

		if string(normalizeContent([]byte(embeddedContent))) != string(normalizeContent(installedData)) {
			t.Errorf("installed skill %s has drifted from embedded template %s", tmpl.TargetPath, tmpl.Name)
		}
	}
}

// TestFramework_BaselineModeAwareness verifies that embedded Cooper skills,
// COOPER.md, and workflow.md document configurable repository modes
// (.cooper/config.json, baseline vs full) from Cooper PR #32.
func TestFramework_BaselineModeAwareness(t *testing.T) {
	checked := []string{
		"skills/cooper-setup",
		"skills/cooper-new-track",
		"skills/cooper-implement",
		"skills/cooper-review",
		"skills/cooper-rfc",
		"skills/cooper-status",
		"docs/COOPER.md",
		"definition/workflow.md",
	}

	for _, name := range checked {
		content, err := GetTemplate(name)
		if err != nil {
			t.Fatalf("failed to read embedded template %s: %v", name, err)
		}
		needles := []string{"baseline", "full"}
		if name != "skills/cooper-new-track" {
			needles = append(needles, ".cooper/config.json")
		}
		for _, needle := range needles {
			if !strings.Contains(content, needle) {
				t.Errorf("embedded template %s is missing %q for Cooper repository mode support", name, needle)
			}
		}
	}
}

// TestFramework_DocsAndWorkflowParity asserts that embedded COOPER.md and
// workflow.md match their installed counterparts in .cooper/.
func TestFramework_DocsAndWorkflowParity(t *testing.T) {
	workspaceRoot := filepath.Join("..", "..")
	for _, name := range []string{"docs/COOPER.md", "definition/workflow.md"} {
		var targetPath string
		for _, tmpl := range ListTemplates() {
			if tmpl.Name == name {
				targetPath = tmpl.TargetPath
				break
			}
		}
		if targetPath == "" {
			t.Fatalf("template %s not found in catalog", name)
		}
		embeddedContent, err := GetTemplate(name)
		if err != nil {
			t.Fatalf("failed to read embedded template %s: %v", name, err)
		}
		installedPath := filepath.Join(workspaceRoot, targetPath)
		installedData, err := os.ReadFile(installedPath)
		if err != nil {
			t.Fatalf("failed to read installed file %s: %v", installedPath, err)
		}
		if string(normalizeContent([]byte(embeddedContent))) != string(normalizeContent(installedData)) {
			t.Errorf("installed file %s has drifted from embedded template %s", targetPath, name)
		}
	}
}

// TestFramework_ReuseBeforeBuilding verifies that embedded Cooper workflow and
// planning/review skills enforce the Reuse Before Building three-tier lookup
// order and design/review checks from Cooper PR #37.
func TestFramework_ReuseBeforeBuilding(t *testing.T) {
	workflowContent, err := GetTemplate("definition/workflow.md")
	if err != nil {
		t.Fatalf("failed to read embedded template definition/workflow.md: %v", err)
	}
	lowerWorkflow := strings.ToLower(workflowContent)
	requiredWorkflowPhrases := []string{
		"reuse before building",
		"the codebase",
		"preferred libraries",
		"declared dependency",
		"transitive dependency",
		"tech-stack change",
		"design.md",
	}
	for _, phrase := range requiredWorkflowPhrases {
		if !strings.Contains(lowerWorkflow, phrase) {
			t.Errorf("definition/workflow.md missing Reuse Before Building phrase %q", phrase)
		}
	}

	sectionIdx := strings.Index(lowerWorkflow, "reuse before building")
	if sectionIdx != -1 {
		section := lowerWorkflow[sectionIdx:]
		codebaseIdx := strings.Index(section, "the codebase")
		preferredIdx := strings.Index(section, "preferred libraries")
		declaredIdx := strings.Index(section, "declared dependency")
		if codebaseIdx != -1 && preferredIdx != -1 && declaredIdx != -1 {
			if !(codebaseIdx < preferredIdx && preferredIdx < declaredIdx) {
				t.Errorf("definition/workflow.md Reuse Before Building lookup order must be codebase -> preferred libraries -> declared dependency")
			}
		}
	}

	skillExpectations := map[string][]string{
		"skills/cooper-new-track": {
			"Reuse check",
			"Reuse check: none",
			"preferred libraries",
			"declared dependencies",
			"transitive",
			"tech-stack change",
		},
		"skills/cooper-review": {
			"Reuse Before Building",
			"Reuse check",
			"preferred librar",
			"declared dependenc",
			"transitive",
		},
	}

	for tmplName, needles := range skillExpectations {
		content, err := GetTemplate(tmplName)
		if err != nil {
			t.Fatalf("failed to read embedded template %s: %v", tmplName, err)
		}
		lower := strings.ToLower(content)
		for _, needle := range needles {
			if !strings.Contains(lower, strings.ToLower(needle)) {
				t.Errorf("embedded template %s missing Reuse Before Building requirement %q", tmplName, needle)
			}
		}
	}
}

// TestFramework_PrePRTrackFinalisation verifies that embedded Cooper skills,
// workflow.md, and COOPER.md place track finalisation before gh pr create and
// contain no obsolete post-approval pre-merge wording (Cooper PR #38).
func TestFramework_PrePRTrackFinalisation(t *testing.T) {
	forbidden := []string{
		"pre-merge",
		"through review fixes",
		"through pr review fixes",
	}

	skillExpectations := map[string][]string{
		"skills/cooper-review": {
			"Pre-PR Finalisation",
			"outside the repository",
			"Pre-PR Finalisation Commit",
			"without recreating `.cooper/active/<track_id>/`",
			"gh pr create",
		},
		"skills/cooper-implement": {
			"pre-PR finalisation",
			"Do not open the PR before applying",
		},
		"skills/cooper-new-track": {
			"deleted before opening the pull request",
		},
		"skills/cooper-setup": {
			"deleted before opening the pull request",
			"pre-PR spec-delta application",
		},
	}

	for tmplName, required := range skillExpectations {
		content, err := GetTemplate(tmplName)
		if err != nil {
			t.Fatalf("failed to read embedded template %s: %v", tmplName, err)
		}
		lower := strings.ToLower(content)
		for _, needle := range required {
			if !strings.Contains(content, needle) {
				t.Errorf("embedded template %s missing pre-PR finalisation phrase %q", tmplName, needle)
			}
		}
		for _, bad := range forbidden {
			if strings.Contains(lower, bad) {
				t.Errorf("embedded template %s still contains obsolete phrase %q", tmplName, bad)
			}
		}
	}

	reviewContent, err := GetTemplate("skills/cooper-review")
	if err != nil {
		t.Fatalf("failed to read embedded template skills/cooper-review: %v", err)
	}
	commitIdx := strings.Index(reviewContent, "Pre-PR Finalisation Commit")
	prIdx := strings.Index(reviewContent, "gh pr create --title")
	if commitIdx == -1 || prIdx == -1 || commitIdx >= prIdx {
		t.Errorf("skills/cooper-review must place Pre-PR Finalisation Commit before gh pr create")
	}

	workflowContent, err := GetTemplate("definition/workflow.md")
	if err != nil {
		t.Fatalf("failed to read embedded template definition/workflow.md: %v", err)
	}
	workflowRequired := []string{
		"deleted before opening the pull request",
		"Pre-PR Finalization Commit",
		"outside the repository",
		"without recreating `.cooper/active/<track_id>/`",
		"gh pr create",
	}
	lowerWorkflow := strings.ToLower(workflowContent)
	for _, needle := range workflowRequired {
		if !strings.Contains(workflowContent, needle) {
			t.Errorf("definition/workflow.md missing pre-PR finalisation phrase %q", needle)
		}
	}
	for _, bad := range forbidden {
		if strings.Contains(lowerWorkflow, bad) {
			t.Errorf("definition/workflow.md still contains obsolete phrase %q", bad)
		}
	}
	finalIdx := strings.Index(workflowContent, "Pre-PR Finalization Commit")
	ghIdx := strings.Index(workflowContent, "gh pr create --title")
	if finalIdx == -1 || ghIdx == -1 || finalIdx >= ghIdx {
		t.Errorf("definition/workflow.md must place Pre-PR Finalization Commit before gh pr create")
	}

	cooperDoc, err := GetTemplate("docs/COOPER.md")
	if err != nil {
		t.Fatalf("failed to read embedded template docs/COOPER.md: %v", err)
	}
	lowerCooperDoc := strings.ToLower(cooperDoc)
	for _, bad := range forbidden {
		if strings.Contains(lowerCooperDoc, bad) {
			t.Errorf("docs/COOPER.md still contains obsolete phrase %q", bad)
		}
	}
	cooperFinalIdx := strings.Index(cooperDoc, "pre-PR finalisation commit")
	cooperPRIdx := strings.Index(cooperDoc, "gh pr create")
	if cooperFinalIdx == -1 || cooperPRIdx == -1 || cooperFinalIdx >= cooperPRIdx {
		t.Errorf("docs/COOPER.md must place pre-PR finalisation commit before gh pr create")
	}
}

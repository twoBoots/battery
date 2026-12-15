# Spec Delta: Barrel Configuration & Project Discovery

## Capability: `barrel-config`

### Requirement 4: Interactive & Non-Interactive Initialization
+ #### Scenario 4.3: Cooper Repository Mode Forwarding in `install.sh`
+ - **GIVEN** a user invoking `install.sh` with `--mode baseline`, `--mode full`, `--mode=baseline`, or `--mode=full`
+ - **WHEN** `install.sh` bootstraps the Cooper foundation
+ - **THEN** it MUST validate that the mode is `baseline` or `full` (failing fast with non-zero exit on invalid values)
+ - **AND** forward `--mode <mode>` to Cooper's `install.sh` so `.cooper/config.json` and mode-appropriate workspace files are scaffolded.

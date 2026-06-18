# AVP-01 - Pressure Calibration Tool

Legacy Go and Vue.js application for pressure-device calibration workflows.

This public repository is a sanitized demo version. The original runtime database, encrypted local configuration, and local test scripts were removed from Git history before publication. The included `database.db` contains only mock demo data.

## What It Does

- Runs a local API and web UI for calibration workflows.
- Stores protocols, operators, devices, references, limits, and settings in SQLite.
- Integrates with pressure devices and industrial interfaces.
- Generates reports and calibration labels.

## Public Demo Data

The repository includes a small mock SQLite database:

- one demo operator
- demo pressure devices
- demo references
- one mock calibration protocol/result

Use it only as sample data for exploring the project structure.

## Notes

- This is archived legacy code, not an actively maintained product.
- Hardware integrations are environment-specific and may require local serial devices.
- Real local databases and configs should stay outside Git.

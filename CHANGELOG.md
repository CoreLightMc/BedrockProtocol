# Changelog

## Unreleased

- First version, taken out of CoreLight 0.5.6. All 254 packets give the same bytes as before in all 33 versions.
- Split the single package into `packet`, `types` and the base package, with a file for every packet and type.
- Added a golden test for all packets in all versions.
- Added `Format`, which knows that 1.26.44 changed packets without a new protocol number.
- Added `Reader.Rest`, `Reader.Skip` and `Writer.Append`.

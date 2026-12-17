# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.3.0](https://github.com/MattermostFederal/mattermost-plugin-template/compare/v0.2.2...v0.3.0) (2026-12-17)


### Features

* add the plugin engineering standard and apply it to the template ([abdda9b](https://github.com/MattermostFederal/mattermost-plugin-template/commit/abdda9ba4cbc1099fafd91752e7c394839d40cb2))
* bring the template up to the plugin engineering standard ([f305afd](https://github.com/MattermostFederal/mattermost-plugin-template/commit/f305afdf5038bdc40c1d8dcbc836f9bbdf6b3e13))
* **docs:** bundle self-hosted docs and /template docs command ([f06ffb3](https://github.com/MattermostFederal/mattermost-plugin-template/commit/f06ffb360bee722dcf8e647c8c3f47b3486e7ef2))
* **docs:** bundle self-hosted docs and /template docs command ([3bbf620](https://github.com/MattermostFederal/mattermost-plugin-template/commit/3bbf6209c4a3068fc285902d48ebd1980e0661e5))
* **preview:** add a .preview hook shared by PR previews and make deploy ([#66](https://github.com/MattermostFederal/mattermost-plugin-template/issues/66)) ([1c40ab4](https://github.com/MattermostFederal/mattermost-plugin-template/commit/1c40ab40b8867a63c85906ee56b2f364553710bf))
* **rhs:** add App Bar icon and docs side panel ([76ff68b](https://github.com/MattermostFederal/mattermost-plugin-template/commit/76ff68b394399858dc7d1705dd3354d1a615e48d))
* **rhs:** add App Bar icon and docs side panel ([3808ec7](https://github.com/MattermostFederal/mattermost-plugin-template/commit/3808ec78ac5ac507db8d3427015a4b9f190aa3a0))
* **rhs:** link Slash commands and Troubleshooting in the docs panel ([6a31d57](https://github.com/MattermostFederal/mattermost-plugin-template/commit/6a31d575be0c2280202e0e38210ee4677b69fee0))
* **security:** gate releases on govulncheck ([#65](https://github.com/MattermostFederal/mattermost-plugin-template/issues/65)) ([6811ca1](https://github.com/MattermostFederal/mattermost-plugin-template/commit/6811ca169413cdc87cebe9957266cd914029244f))


### Bug Fixes

* address PR [#86](https://github.com/MattermostFederal/mattermost-plugin-template/issues/86) review feedback (settings order, verbatim docs, tests, admin guide) ([d5cd055](https://github.com/MattermostFederal/mattermost-plugin-template/commit/d5cd055a107ad25f1b148ecfa45bbb410b3d5fad))
* address PR [#87](https://github.com/MattermostFederal/mattermost-plugin-template/issues/87) review feedback (dedupe docs links, light-theme icon, tests, docs.html) ([b2be3ad](https://github.com/MattermostFederal/mattermost-plugin-template/commit/b2be3ad44d805b07d5bdd16d86c9c033fe7c09c4))
* apply TPFDD lessons to the plugin engineering standard ([#82](https://github.com/MattermostFederal/mattermost-plugin-template/issues/82)) ([0885060](https://github.com/MattermostFederal/mattermost-plugin-template/commit/0885060c1d85d1f4ea8868efdb257601ba18f12c))
* **build:** build Go tools with the module's toolchain ([#61](https://github.com/MattermostFederal/mattermost-plugin-template/issues/61)) ([f80164c](https://github.com/MattermostFederal/mattermost-plugin-template/commit/f80164c90cf6e0c0d912bbd407ad739d4daa0eb5))
* bump Go to 1.26.12 and golang.org/x/net to v0.64.0 for govulncheck ([b3b5900](https://github.com/MattermostFederal/mattermost-plugin-template/commit/b3b5900efb89f12b9d3f106f430d6b7497184490))
* **docs:** prefix banner links with the SiteURL subpath ([e479d8f](https://github.com/MattermostFederal/mattermost-plugin-template/commit/e479d8fe11f58ec7920f816d25db30cceb5b072d))
* **docs:** put the docs banner above the agents setting ([2eed8a0](https://github.com/MattermostFederal/mattermost-plugin-template/commit/2eed8a068628de4ec4d2b14b1fa31159736b25e3))
* **manifest:** keep DocsBanner first in System Console settings with full metadata ([ca4fc7b](https://github.com/MattermostFederal/mattermost-plugin-template/commit/ca4fc7b4d05603a0609a6d790930ffff9d5ce645))
* **rhs:** keep the Open Documentation button text white ([5c1b042](https://github.com/MattermostFederal/mattermost-plugin-template/commit/5c1b04280fed908dc60d2abf6af882fcdcdae417))
* **rhs:** prefix the side panel docs links and App Bar icon with the SiteURL subpath ([b1d48ee](https://github.com/MattermostFederal/mattermost-plugin-template/commit/b1d48eec80924d76488f3f026765921613747c9b))
* **rhs:** rename App Bar icon to app-bar-icon.svg with inline white fill ([61a8c0f](https://github.com/MattermostFederal/mattermost-plugin-template/commit/61a8c0ffdc6b9f43b33b8e00fe1e49fda04a627d))
* **rhs:** use the official Mattermost icon PNG for the App Bar ([e053880](https://github.com/MattermostFederal/mattermost-plugin-template/commit/e053880429749ee4c37ad2ab543d07520c8e67d1))
* **rhs:** use the white Mattermost mark on the App Bar ([04c3672](https://github.com/MattermostFederal/mattermost-plugin-template/commit/04c367289c89dd226307eff5cc5938ec33fb87db))


### Dependencies

* **actions:** bump the actions-minor-patch group across 1 directory with 8 updates ([8beabd9](https://github.com/MattermostFederal/mattermost-plugin-template/commit/8beabd9baa0646b9045644394c2003064696b904))
* combine open Dependabot updates (Go, webapp, actions) ([#70](https://github.com/MattermostFederal/mattermost-plugin-template/issues/70)) ([f21d021](https://github.com/MattermostFederal/mattermost-plugin-template/commit/f21d021b6d242e3ef209fea75a71dc41602de8b7))
* **go:** bump github.com/mattermost/mattermost/server/public ([a1b4a8a](https://github.com/MattermostFederal/mattermost-plugin-template/commit/a1b4a8a1500d8064cb26d83b063d76e2099d5a80))
* **webapp:** bump the npm-minor-patch group across 1 directory with 16 updates ([1414085](https://github.com/MattermostFederal/mattermost-plugin-template/commit/1414085fd4e5db520eda705ca245a83443a595af))

## [0.2.2](https://github.com/MattermostFederal/mattermost-plugin-template/compare/v0.2.1...v0.2.2) (2026-10-13)


### Bug Fixes

* **ci:** add a manifest name command for the release workflow ([#59](https://github.com/MattermostFederal/mattermost-plugin-template/issues/59)) ([d10e79a](https://github.com/MattermostFederal/mattermost-plugin-template/commit/d10e79a261ae37d81ab6ea6acd9875b6ea11e057))

## [0.2.1](https://github.com/MattermostFederal/mattermost-plugin-template/compare/v0.2.0...v0.2.1) (2026-10-13)


### Bug Fixes

* **ci:** pin Grype and cyclonedx-gomod so the release build installs them ([#57](https://github.com/MattermostFederal/mattermost-plugin-template/issues/57)) ([63e50c5](https://github.com/MattermostFederal/mattermost-plugin-template/commit/63e50c58b163d9ef23fd7bc6f817e364af049bc5))

## [0.2.0](https://github.com/MattermostFederal/mattermost-plugin-template/compare/v0.1.3...v0.2.0) (2026-10-13)


### Features

* build the plugin offline in an air-gapped enclave ([536edb9](https://github.com/MattermostFederal/mattermost-plugin-template/commit/536edb9f29b0791f574fdb8728130315a1b3561c))
* build the plugin offline in an air-gapped enclave ([f68fc4b](https://github.com/MattermostFederal/mattermost-plugin-template/commit/f68fc4b00ab8dc3e783a1433fd7b6c4558af8052))


### Bug Fixes

* catch a stale npm cache in preflight, not at build time ([50792cf](https://github.com/MattermostFederal/mattermost-plugin-template/commit/50792cfe445ce109bf500175c43b3810ef785cc0))
* **ci:** least-privilege secrets + correct SARIF ref on release call ([7fa9d3f](https://github.com/MattermostFederal/mattermost-plugin-template/commit/7fa9d3f19eece515a82102773b5d55b418703145))
* **ci:** publish release assets via reusable workflow ([6a594d3](https://github.com/MattermostFederal/mattermost-plugin-template/commit/6a594d39cd51b23fc166f7ac5c954b7e755826fa))
* **ci:** publish release assets via reusable workflow ([f9fb57e](https://github.com/MattermostFederal/mattermost-plugin-template/commit/f9fb57eec631aebcccbdb92b65dee224dbfc6b4e))
* **ci:** set Grype fail-build to false to unblock dependabot PRs ([52ff964](https://github.com/MattermostFederal/mattermost-plugin-template/commit/52ff9645b6e38b1953ec5b5f117d2784a8748cd5))
* **ci:** set Grype fail-build to false to unblock dependabot PRs ([02465c3](https://github.com/MattermostFederal/mattermost-plugin-template/commit/02465c33c4518c28763d601aaee1f3ad8920289a))
* **deps:** bump Go to 1.26.7 and mattermost/server/public to v0.4.4 ([c2ef8a2](https://github.com/MattermostFederal/mattermost-plugin-template/commit/c2ef8a2712cd3405adf54bad8541bf84ed87bb3d))
* **deps:** bump vulnerable Go deps and CodeQL CLI ([#56](https://github.com/MattermostFederal/mattermost-plugin-template/issues/56)) ([58d7ba6](https://github.com/MattermostFederal/mattermost-plugin-template/commit/58d7ba6428a56daa6d83dd368c1c67e899754940))
* make offline mode hold against the command line, and fail fast ([355670f](https://github.com/MattermostFederal/mattermost-plugin-template/commit/355670f9d6218b616187673e57d02a3b4b3fa542))
* pin Node 22 in .nvmrc to match CI and dependency engines ([11a182b](https://github.com/MattermostFederal/mattermost-plugin-template/commit/11a182b4516ad6d6bf7b8ef1902b5c712bdc7f2d))
* pin Node 22 in .nvmrc to match CI and dependency engines ([0edb1b6](https://github.com/MattermostFederal/mattermost-plugin-template/commit/0edb1b60a550f6d069202eb011ff8dafecd526aa))
* strip --mod as well as -mod from offline GOFLAGS ([10c502c](https://github.com/MattermostFederal/mattermost-plugin-template/commit/10c502c1651b5f9d68031bdd9963f0747974828a))
* strip -mod from GO_BUILD_FLAGS and GO_TEST_FLAGS when offline ([444fbb4](https://github.com/MattermostFederal/mattermost-plugin-template/commit/444fbb45ae239b4d36dc023fc1cccc3d93cdc055))


### Dependencies

* **actions:** bump github/codeql-action/upload-sarif ([05633d7](https://github.com/MattermostFederal/mattermost-plugin-template/commit/05633d724696ddc9a0e110916e041c25184b588a))
* **actions:** bump the actions-minor-patch group across 1 directory with 2 updates ([a12b6e3](https://github.com/MattermostFederal/mattermost-plugin-template/commit/a12b6e3ab6feeced14c24a8e64491fa3671adeee))
* **actions:** bump the actions-minor-patch group across 1 directory with 4 updates ([#51](https://github.com/MattermostFederal/mattermost-plugin-template/issues/51)) ([8c00692](https://github.com/MattermostFederal/mattermost-plugin-template/commit/8c00692d85be1df10a793587e36d3b25261216d1))
* **webapp:** bump the npm-minor-patch group across 1 directory with 15 updates ([#52](https://github.com/MattermostFederal/mattermost-plugin-template/issues/52)) ([91ec30c](https://github.com/MattermostFederal/mattermost-plugin-template/commit/91ec30c83e08c10c110be1e59c525a770a81af34))
* **webapp:** bump the npm-minor-patch group across 1 directory with 8 updates ([8e10415](https://github.com/MattermostFederal/mattermost-plugin-template/commit/8e1041580f25610f7a0e7d13b720b9e06893ded9))
* **webapp:** bump the npm-minor-patch group in /webapp with 3 updates ([d71269f](https://github.com/MattermostFederal/mattermost-plugin-template/commit/d71269f498f4220fbcb2c32dbf3dbffc67aa03e0))

## [0.1.3](https://github.com/MattermostFederal/mattermost-plugin-template/compare/v0.1.2...v0.1.3) (2026-08-03)


### Bug Fixes

* **deps:** bump Go + npm deps to clear HIGH CVEs blocking the Grype gate ([55f9fb7](https://github.com/MattermostFederal/mattermost-plugin-template/commit/55f9fb7c57b0e02aa524830bedc81d174f61cc26))


### Dependencies

* **actions:** Bump actions/setup-go from 6.5.0 to 7.0.0 ([8980846](https://github.com/MattermostFederal/mattermost-plugin-template/commit/8980846a8030dd758982386476e5023dc9ba69ba))
* **actions:** Bump actions/setup-node from 6.4.0 to 7.0.0 ([d0c713b](https://github.com/MattermostFederal/mattermost-plugin-template/commit/d0c713b529928e2f47d30d765c987d2aa1271109))
* **actions:** Bump the actions-minor-patch group across 1 directory with 2 updates ([cf33824](https://github.com/MattermostFederal/mattermost-plugin-template/commit/cf3382450a1698d35aa804a94e55d5abde4cddf0))
* **webapp:** Bump the npm-minor-patch group across 1 directory with 13 updates ([2843573](https://github.com/MattermostFederal/mattermost-plugin-template/commit/2843573c6128bb24eb60b7a9f3f8262b7358a2cf))

## [0.1.2](https://github.com/MattermostFederal/mattermost-plugin-template/compare/v0.1.1...v0.1.2) (2026-07-13)


### Bug Fixes

* **ci:** make Grype/CodeQL SARIF ingestible + visibility-aware upload ([8240d2b](https://github.com/MattermostFederal/mattermost-plugin-template/commit/8240d2b9a114bebb33497b9eea105edffeecdc14))
* **ci:** make Grype/CodeQL SARIF ingestible + visibility-aware upload ([068059f](https://github.com/MattermostFederal/mattermost-plugin-template/commit/068059f26fcf512676c01fddd45e974b7263b8f5))


### Dependencies

* **actions:** Bump the actions-minor-patch group with 2 updates ([a0ab947](https://github.com/MattermostFederal/mattermost-plugin-template/commit/a0ab947d10181c9fed5dae29174a797efa12c330))
* **webapp:** Bump the npm-minor-patch group in /webapp with 2 updates ([285e32e](https://github.com/MattermostFederal/mattermost-plugin-template/commit/285e32ec272fd66fafbabd0f5c172a8d198236e0))

## [0.1.1](https://github.com/MattermostFederal/mattermost-plugin-template/compare/v0.1.0...v0.1.1) (2026-07-06)


### Bug Fixes

* **ci:** mkdir dist in codeql-go/codeql-js before writing SARIF ([d1f6233](https://github.com/MattermostFederal/mattermost-plugin-template/commit/d1f6233cbe6f3e5e018ec1f8bb8a15789583350e))
* **dependabot:** ignore eslint majors + drop include:scope double-scope ([53ce60b](https://github.com/MattermostFederal/mattermost-plugin-template/commit/53ce60b96bdcf3cbe6b657b7e3b24d44d59a2c87))
* **dependabot:** ignore eslint majors + fix double-scope commit prefixes ([9e52dda](https://github.com/MattermostFederal/mattermost-plugin-template/commit/9e52dda3bd10b1a7b0654873fe51c8e9f0e0d398))


### Dependencies

* **actions:** Bump actions/cache from 4.2.3 to 6.1.0 ([0dbfdaf](https://github.com/MattermostFederal/mattermost-plugin-template/commit/0dbfdaf3aac6c705fee1663fc5f21a7ff2b50fb0))
* **actions:** Bump actions/upload-artifact from 4.4.3 to 7.0.1 ([39e8847](https://github.com/MattermostFederal/mattermost-plugin-template/commit/39e884730626ba98699d9a9d1baf167fc67a425e))
* **actions:** Bump github/codeql-action/upload-sarif ([c34b70c](https://github.com/MattermostFederal/mattermost-plugin-template/commit/c34b70cd3b1e54b5a7f77840a68a3cc683c7c94d))
* **actions:** Bump googleapis/release-please-action from 4.2.0 to 5.0.0 ([4c7f7c8](https://github.com/MattermostFederal/mattermost-plugin-template/commit/4c7f7c8c6eac3ba5813277fd80abead6de47659c))

## [Unreleased]

### Added
- Initial plugin template.

# Changelog

## [1.4.0](https://github.com/rixlhq/terraform-provider-clickup/compare/v1.3.0...v1.4.0) (2026-12-26)


### Features

* fix PR [#55](https://github.com/rixlhq/terraform-provider-clickup/issues/55) parity gaps and add auto-discovered OpenAPI parity suites ([3c464ef](https://github.com/rixlhq/terraform-provider-clickup/commit/3c464ef57c0c278bb46fecfce380fdad685456d9))
* **tools:** add pure-Go auditcoverage CLI with exact V2 and V3 matching ([014eb00](https://github.com/rixlhq/terraform-provider-clickup/commit/014eb00be429cd53735d1493d57b970a0e687b47))
* **tools:** add pure-Go codegen CLIs replacing Python scripts ([a0364a1](https://github.com/rixlhq/terraform-provider-clickup/commit/a0364a179b51705e37f3ef6f1d1e15f805d7033a))


### Bug Fixes

* **audit-logs:** validate applicability enum values ([5844211](https://github.com/rixlhq/terraform-provider-clickup/commit/5844211eaf38aaca317816240ca1792e84d6f058))
* **bulk-time-in-status:** use task_ids path and ensure raw data source schema is initialized on Read ([28cf7db](https://github.com/rixlhq/terraform-provider-clickup/commit/28cf7db1a38510dccd015e9d023de723f351fdf1))
* **checklist-item:** add skipRead to avoid bogus GET requests ([f079ace](https://github.com/rixlhq/terraform-provider-clickup/commit/f079ace99189fc64fb13aa47cccecdf70d5ac124))
* **codegen:** mark generated secrets sensitive and add view UseStateForUnknown ([108f481](https://github.com/rixlhq/terraform-provider-clickup/commit/108f4812057df9d9dfe3cde41c129dd383f06724))
* **comments:** add missing request-body fields and clean parity allowlist ([ab88a17](https://github.com/rixlhq/terraform-provider-clickup/commit/ab88a17e6336478963d9d4abf43dd21cecfbf17a))
* **comments:** support assignee updates and preserve comment_id state ([6d659cb](https://github.com/rixlhq/terraform-provider-clickup/commit/6d659cb3ef8203d5ec98178456423e50e575f3fd))
* **folder:** move folder via /position on parent_folder_id change and clear when unnested ([9e49273](https://github.com/rixlhq/terraform-provider-clickup/commit/9e49273a10b405410c64e7605886ff66b5dc4600))
* **provider:** fix remaining update/collection bugs and test all 33 resources ([d4742de](https://github.com/rixlhq/terraform-provider-clickup/commit/d4742deb15887cea09c039a610b9456d87348e0b))
* **provider:** require replace on create-only key_result and chat_channel fields ([6a8e840](https://github.com/rixlhq/terraform-provider-clickup/commit/6a8e840dd50dd842578eaf1baa7dc9d72c5930be))
* **provider:** require replace on space_tag.space_id and user_group.team_id ([fde423b](https://github.com/rixlhq/terraform-provider-clickup/commit/fde423b18561cb198b1e0705405a1802828e2974))
* **provider:** resolve nested unknown values inside collections ([05b993a](https://github.com/rixlhq/terraform-provider-clickup/commit/05b993a971cb0f016e6dbe90d9136056b5c8f19e))
* **task-time:** support nested interval lookup in GET /v2/task/{task_id}/time ([b3e7f02](https://github.com/rixlhq/terraform-provider-clickup/commit/b3e7f024e34e8c2aa589b002136de7a2b69ea21c))
* **team-access:** implement Read, email-matched ID extraction, and optional username update ([a146630](https://github.com/rixlhq/terraform-provider-clickup/commit/a146630dd037ade35f7f325d67e60d2a32189a55))

## [1.3.0](https://github.com/rixlhq/terraform-provider-clickup/compare/v1.2.0...v1.3.0) (2026-12-26)


### Features

* **tools:** add OpenAPI drift checker CLI for ClickUp V2 and V3 ([86dcee6](https://github.com/rixlhq/terraform-provider-clickup/commit/86dcee64c944201524278828aee70a2c75589ae9))
* **v3:** sync ClickUp API v3 OpenAPI baseline and typed client ([6be1b1f](https://github.com/rixlhq/terraform-provider-clickup/commit/6be1b1f9c0cf4b681d7a8958248f16f4e7651a0f))


### Bug Fixes

* **audit-logs:** align data source with typed V3 response schema ([f1c9872](https://github.com/rixlhq/terraform-provider-clickup/commit/f1c98729df9c69605fd6aa47b368cf34f9faeab0))
* **chat-channel:** align resource with updated V3 API spec ([4813c79](https://github.com/rixlhq/terraform-provider-clickup/commit/4813c79993ff0d984db3a4caef58b0940f05cb36))
* **clickupv3:** normalize null optional fields in chat channel responses ([cf83be8](https://github.com/rixlhq/terraform-provider-clickup/commit/cf83be8e7953e3835aa6ac408adcf47126bedee0))

## [1.2.0](https://github.com/rixlhq/terraform-provider-clickup/compare/v1.1.0...v1.2.0) (2026-12-19)


### Features

* **docs:** add Registry guides, examples, and subcategories ([bcc18af](https://github.com/rixlhq/terraform-provider-clickup/commit/bcc18afeff160d76aef58da68d836b76dad19bfc))
* **docs:** regenerate Registry docs for new guides and examples ([7e3b7ae](https://github.com/rixlhq/terraform-provider-clickup/commit/7e3b7aeed87854f1f0b9c683c5fccfd189893cfd))
* **provider:** add Registry descriptions for resources and data sources ([0bcad41](https://github.com/rixlhq/terraform-provider-clickup/commit/0bcad414390d4ef9ed102026e5554121798d68c8))
* **tools:** replace Python docs subcategory tool with Go command ([cff8805](https://github.com/rixlhq/terraform-provider-clickup/commit/cff88052e21d478bb57075baf8432a6f8458b6cf))

## [1.1.0](https://github.com/rixlhq/terraform-provider-clickup/compare/v1.0.0...v1.1.0) (2026-12-19)


### Features

* **task-comment:** support comment_markdown on create ([a8e974e](https://github.com/rixlhq/terraform-provider-clickup/commit/a8e974e9a19d7b4a8c033fe1b5295fa8a4e9f9d5))
* **task-comment:** support comment_markdown on create ([43e32bf](https://github.com/rixlhq/terraform-provider-clickup/commit/43e32bf5fd4917a8eee529465a01537082a94583))


### Bug Fixes

* **test:** check json.Marshal errors in mock handlers ([49d22f1](https://github.com/rixlhq/terraform-provider-clickup/commit/49d22f1b20c4067c7e94d6de8da6c17c4657dc37))
* **test:** check json.Marshal errors in task comment test ([65d250c](https://github.com/rixlhq/terraform-provider-clickup/commit/65d250c453efdcfc81fdd833340f4fc651f1336c))
* **test:** check json.Marshal errors in task comment test ([ec133c6](https://github.com/rixlhq/terraform-provider-clickup/commit/ec133c6c8b50538f6728903f65a4c42f0ffa59b3))

## [1.0.0](https://github.com/rixlhq/terraform-provider-clickup/compare/v0.3.2...v1.0.0) (2026-10-19)


### ⚠ BREAKING CHANGES

* Strict plan-time schema validation and updated error formatting. Provider now targets v1.0.0.

### Features

* bump provider to v1.0.0 with plan-time validation and modern architecture ([eeae180](https://github.com/rixlhq/terraform-provider-clickup/commit/eeae180997c8c676767335349c5e9917d44bc48d))
* **client:** add automatic exponential backoff and rate-limit retry handling ([c1629d3](https://github.com/rixlhq/terraform-provider-clickup/commit/c1629d3e737f19c49d051fb2f98b319cdad72d31))
* **provider:** add plan-time attribute and relation validation ([6f7b052](https://github.com/rixlhq/terraform-provider-clickup/commit/6f7b052926ebd6379f0cd27120280dce825ba66d))
* **provider:** add resource import support across folder, space, task, list, and team resources ([53dcad5](https://github.com/rixlhq/terraform-provider-clickup/commit/53dcad58ec7190c1379c00df4e1d48dbff65b8af))


### Bug Fixes

* **client,provider:** include trace_id in API errors and permit unassigned key results ([77f899f](https://github.com/rixlhq/terraform-provider-clickup/commit/77f899f25a477467494b8055c6b42d51f683769f))
* **client:** format structured API errors with nested field details ([dae519e](https://github.com/rixlhq/terraform-provider-clickup/commit/dae519efb4a40737831539c5d311a56d3e5ed636))
* **provider:** allow replace tag action and protocol-free webhook endpoints ([0acc2d7](https://github.com/rixlhq/terraform-provider-clickup/commit/0acc2d710f899f5f7315c182001444c7d91ff681))

## [0.3.2](https://github.com/rixlhq/terraform-provider-clickup/compare/v0.3.1...v0.3.2) (2026-09-13)


### Bug Fixes

* CI fmt gate plus mock TF_ACC, audit tool, README gaps ([4c3a719](https://github.com/rixlhq/terraform-provider-clickup/commit/4c3a71998f8bf402a64262f03a3d5578254ffd08))
* **ci:** keep parallel steps, add fmt gate and mock TF_ACC coverage ([ff00f55](https://github.com/rixlhq/terraform-provider-clickup/commit/ff00f557267e4038497673c7daeaef37c2ae03c9))
* **ci:** replace invalid parallel block with sequential steps ([26d1f6c](https://github.com/rixlhq/terraform-provider-clickup/commit/26d1f6c7b7633f774a4bbecd1a95235da6fbf1ba))
* **ci:** update ClickUp V2 spec download URL and bypass bot check ([04a5913](https://github.com/rixlhq/terraform-provider-clickup/commit/04a5913df0f0d10a00e2b50317f9be66cf107cbd))
* **tools:** make audit_coverage usable without generated config ([8cb96e8](https://github.com/rixlhq/terraform-provider-clickup/commit/8cb96e80cec25487cc201a78eef0927087b47775))
* **tools:** validate audit config shape before use ([94ee9b2](https://github.com/rixlhq/terraform-provider-clickup/commit/94ee9b2053455bc5d0950e412c7987beb9523354))
* **workflows:** set timeout for CI, release, and spec regeneration jobs ([569910e](https://github.com/rixlhq/terraform-provider-clickup/commit/569910e16843355621e529980db6b8d8387faf3c))

## [0.3.1](https://github.com/rixlhq/terraform-provider-clickup/compare/v0.3.0...v0.3.1) (2026-08-24)


### Bug Fixes

* **release:** use_existing_draft to prevent duplicate releases ([8112ec5](https://github.com/rixlhq/terraform-provider-clickup/commit/8112ec59c4559a13f4b3c41671ba3ef070392324))

## [0.3.0](https://github.com/rixlhq/terraform-provider-clickup/compare/v0.2.0...v0.3.0) (2026-08-24)


### Features

* V3 client + 19 V2 resources + release draft fix ([#12](https://github.com/rixlhq/terraform-provider-clickup/issues/12)) ([4e42618](https://github.com/rixlhq/terraform-provider-clickup/commit/4e426185e0e94dc01a214d34ace8616c36875d46))


### Bug Fixes

* **v2:** address CodeRabbit review comments on resource implementations ([af944a2](https://github.com/rixlhq/terraform-provider-clickup/commit/af944a2368e004fbcb76c727b2476dea9cda0e96))
* **v2:** fix task_dependency DELETE query params, time_entry stop field, checklist_item ID extraction ([eca10ef](https://github.com/rixlhq/terraform-provider-clickup/commit/eca10ef1ba75a0c8b48e1400b3cf2fa70dff4187))

## [0.2.0](https://github.com/rixlhq/terraform-provider-clickup/compare/v0.1.1...v0.2.0) (2026-08-24)


### Features

* **v3:** generate ogen V3 client and add chat_channel resource + audit_logs data source ([e58c180](https://github.com/rixlhq/terraform-provider-clickup/commit/e58c18017cf7bdbaf9d22855ff6721d470bfb9d3))


### Bug Fixes

* **v3:** handle HTTP 204 empty body, fix lint, add tests and docs ([a0bb889](https://github.com/rixlhq/terraform-provider-clickup/commit/a0bb889d933c198465b3f26aedbadcc96455ba32))

## [0.1.1](https://github.com/rixlhq/terraform-provider-clickup/compare/v0.1.0...v0.1.1) (2026-08-24)


### Bug Fixes

* **docs:** generate registry docs for all resources and data sources ([6cbed18](https://github.com/rixlhq/terraform-provider-clickup/commit/6cbed1820f3618cbc87039c85e8c3a9130200538))

## [0.1.0](https://github.com/rixlhq/terraform-provider-clickup/compare/v0.0.1...v0.1.0) (2026-08-19)


### Features

* **provider:** add clickup_chat_channel resource ([4b6b898](https://github.com/rixlhq/terraform-provider-clickup/commit/4b6b8981ef03fe09126856baa40cdf8a46d63945))
* **provider:** add generic CRUD, hand-written resources and generated v2 schemas ([37eb49e](https://github.com/rixlhq/terraform-provider-clickup/commit/37eb49e08258eac5011d34fd46c2e8c69d2f4f4a))
* **provider:** add hand-written clickup_folder resource ([aed594a](https://github.com/rixlhq/terraform-provider-clickup/commit/aed594a0e521e4875b14881406f32e196c470aa6))
* **provider:** add list-read support and comment resources ([5bdb5ab](https://github.com/rixlhq/terraform-provider-clickup/commit/5bdb5ab84bb65aa03bebc8e26988566d55aab2a8))
* **provider:** generate data sources from ClickUp OpenAPI v3 spec ([e848da3](https://github.com/rixlhq/terraform-provider-clickup/commit/e848da300f353d92e06c33c818e3344feab33857))
* **provider:** regenerate all v2 data sources, add goal resource and webhook resource ([56c62fb](https://github.com/rixlhq/terraform-provider-clickup/commit/56c62fbff1c530c35db56426216c010fca3af4b0))
* **provider:** switch to ClickUp API v2 and add generic CRUD resources ([cc613ac](https://github.com/rixlhq/terraform-provider-clickup/commit/cc613ac766843cae07a0e97db08a53a14e7f502a))


### Bug Fixes

* **clickupclient:** use json.Marshal in TestServer.RegisterStatic ([a9be772](https://github.com/rixlhq/terraform-provider-clickup/commit/a9be7727fc01f822899e614eef43137fe3da110d))
* **goal:** unwrap read response and transform owners list ([cacea51](https://github.com/rixlhq/terraform-provider-clickup/commit/cacea51183123d3dab084557f2c63e794b3649e0))
* paginate list reads, RequiresReplace for create scope, preserve missing fields, require comment text ([b5ac467](https://github.com/rixlhq/terraform-provider-clickup/commit/b5ac467dcc2493b97844654048682e14e4cdd5e3))
* **provider:** load schema per CRUD op and use full schema type for path params ([8342fda](https://github.com/rixlhq/terraform-provider-clickup/commit/8342fda8b3852129e06f0dee39d3fb17fd9b00bf))
* **provider:** remove schema cache and recover state on failed reads ([6e770e7](https://github.com/rixlhq/terraform-provider-clickup/commit/6e770e7450d6e1bca8dde65c34740224a5008c72))
* **space_tag:** rename color keys for update body ([18da003](https://github.com/rixlhq/terraform-provider-clickup/commit/18da0037b77129c5d3f9641e7a16c371c13830ec))
* **tools:** derive resource names from selected read, warn on missing packages, fix $ref and parameter handling ([b3ef6df](https://github.com/rixlhq/terraform-provider-clickup/commit/b3ef6df483181605c547f56f14d3f3e7e720984c))
* **user_group:** default members to empty add/rem on create ([0251fab](https://github.com/rixlhq/terraform-provider-clickup/commit/0251fabddde96a49257f9f1b7604fcf1a3101e93))
* **webhook:** not-found handling, scope-id parsing, RequiresReplace, ImportState, health status ([aeca814](https://github.com/rixlhq/terraform-provider-clickup/commit/aeca8146088397eaa0caa5b3bff6f32a92fe7154))

# Changelog

## [0.1.9](https://github.com/Backupta-OSS/terraform-provider-datadoggo/compare/v0.1.8...v0.1.9) (2026-12-15)


### Features

* add cells.json fixture and update test to load from new path ([#26](https://github.com/Backupta-OSS/terraform-provider-datadoggo/issues/26)) ([083e51f](https://github.com/Backupta-OSS/terraform-provider-datadoggo/commit/083e51f2164cd6c446f15cd65dd5b772b476803b))
* add Datadog Notebook resource and associated tests ([#3](https://github.com/Backupta-OSS/terraform-provider-datadoggo/issues/3)) ([8cbe690](https://github.com/Backupta-OSS/terraform-provider-datadoggo/commit/8cbe69006a9a412109102130eb08d1c74a0e26f2))
* add permissions for issues and pull requests in workflows ([#46](https://github.com/Backupta-OSS/terraform-provider-datadoggo/issues/46)) ([269bdbf](https://github.com/Backupta-OSS/terraform-provider-datadoggo/commit/269bdbfd34ba3b1467860ff9724d2e94651b6f4d))
* add release please workflow ([#10](https://github.com/Backupta-OSS/terraform-provider-datadoggo/issues/10)) ([becd6ee](https://github.com/Backupta-OSS/terraform-provider-datadoggo/commit/becd6eee7cae3f79510c8032584c66f944104fe9))
* add release workflow ([#17](https://github.com/Backupta-OSS/terraform-provider-datadoggo/issues/17)) ([89426a2](https://github.com/Backupta-OSS/terraform-provider-datadoggo/commit/89426a2c8bc2a7c4b0eea0db884580026f666c84))
* rebrand provider from datadoggy to datadoggo ([#30](https://github.com/Backupta-OSS/terraform-provider-datadoggo/issues/30)) ([d343d3a](https://github.com/Backupta-OSS/terraform-provider-datadoggo/commit/d343d3a8971c068d8c4fdbad2f395dab6a4b3873))
* rename provider and resource to datadoggy ([#9](https://github.com/Backupta-OSS/terraform-provider-datadoggo/issues/9)) ([62a2a7a](https://github.com/Backupta-OSS/terraform-provider-datadoggo/commit/62a2a7a9d33973d6569a071c9c926d0054c1a1e4))
* Workload Identity Federation and the notebook validator fix (v0.1.8) ([#11](https://github.com/Backupta-OSS/terraform-provider-datadoggo/issues/11)) ([30d3668](https://github.com/Backupta-OSS/terraform-provider-datadoggo/commit/30d36684b0c100eb04ae8ca03a9c2a571e6b3a80))


### Bug Fixes

* add id-token permission to release please workflow ([#12](https://github.com/Backupta-OSS/terraform-provider-datadoggo/issues/12)) ([dc53225](https://github.com/Backupta-OSS/terraform-provider-datadoggo/commit/dc53225171ec3acd6ab6ebf80cc91b448e7adc2c))
* add missing token configuration for release please action ([#11](https://github.com/Backupta-OSS/terraform-provider-datadoggo/issues/11)) ([3041995](https://github.com/Backupta-OSS/terraform-provider-datadoggo/commit/304199502b42d62f106ba3cbcab16a0af2eef74a))
* add newline at end of notebook_resource.go file ([#23](https://github.com/Backupta-OSS/terraform-provider-datadoggo/issues/23)) ([53cf3a6](https://github.com/Backupta-OSS/terraform-provider-datadoggo/commit/53cf3a69eab70815ab4d48901b8ea681c3ce0086))
* failed acceptance tests ([#8](https://github.com/Backupta-OSS/terraform-provider-datadoggo/issues/8)) ([8175f26](https://github.com/Backupta-OSS/terraform-provider-datadoggo/commit/8175f26767871b4da4e903132d1afce08c8a865d))
* harden retry, validation, and state reconciliation ([#53](https://github.com/Backupta-OSS/terraform-provider-datadoggo/issues/53)) ([8f0f79b](https://github.com/Backupta-OSS/terraform-provider-datadoggo/commit/8f0f79b5921dedf1fe44b985292937ef795237a1))
* preserve explicit empty available_values through API round-trip ([#44](https://github.com/Backupta-OSS/terraform-provider-datadoggo/issues/44)) ([dc97cec](https://github.com/Backupta-OSS/terraform-provider-datadoggo/commit/dc97cec32ca8818e258e3dd31ad65993ef2a732b))
* resolve all bugs identified in security and correctness review ([#34](https://github.com/Backupta-OSS/terraform-provider-datadoggo/issues/34)) ([9387f89](https://github.com/Backupta-OSS/terraform-provider-datadoggo/commit/9387f8996bcf25d433c712a63987fe0d97fdba6f))
* support graph_size for list_stream cells ([#43](https://github.com/Backupta-OSS/terraform-provider-datadoggo/issues/43)) ([c2ddf5b](https://github.com/Backupta-OSS/terraform-provider-datadoggo/commit/c2ddf5bcca1faeebcedb51f9ac79416f8b84c2be))
* update path for loading cells.json fixture in unit test ([#28](https://github.com/Backupta-OSS/terraform-provider-datadoggo/issues/28)) ([c3edd7c](https://github.com/Backupta-OSS/terraform-provider-datadoggo/commit/c3edd7c17b8f35362d908ad8e2be20a62d52ba24))

## [0.1.8](https://github.com/Backupta-OSS/terraform-provider-datadoggo/compare/v0.1.7...v0.1.8) (2026-12-15)


### Features

* authenticate with Workload Identity Federation ([e89922a](https://github.com/Backupta-OSS/terraform-provider-datadoggo/commit/e89922a00d14b0d13b11259b5aee4f26172e5fe4))


### Bug Fixes

* point the provider source at backupta-oss/datadoggo ([#11](https://github.com/Backupta-OSS/terraform-provider-datadoggo/issues/11)) ([30d3668](https://github.com/Backupta-OSS/terraform-provider-datadoggo/commit/30d36684b0c100eb04ae8ca03a9c2a571e6b3a80))
* send the delegated-token request to the org site, not datadoghq.com ([#11](https://github.com/Backupta-OSS/terraform-provider-datadoggo/issues/11)) ([30d3668](https://github.com/Backupta-OSS/terraform-provider-datadoggo/commit/30d36684b0c100eb04ae8ca03a9c2a571e6b3a80))
* skip the API-key validation call under federation ([2600a29](https://github.com/Backupta-OSS/terraform-provider-datadoggo/commit/2600a293bc3e9f4573e2aab8058bc774cf6069e4))
* stop notebook drift the plan cannot see, and keep what the API returns ([#11](https://github.com/Backupta-OSS/terraform-provider-datadoggo/issues/11)) ([30d3668](https://github.com/Backupta-OSS/terraform-provider-datadoggo/commit/30d36684b0c100eb04ae8ca03a9c2a571e6b3a80))
* validate a notebook's time when other attributes are still unknown ([#11](https://github.com/Backupta-OSS/terraform-provider-datadoggo/issues/11)) ([30d3668](https://github.com/Backupta-OSS/terraform-provider-datadoggo/commit/30d36684b0c100eb04ae8ca03a9c2a571e6b3a80))

## [0.1.7](https://github.com/nguyenanhducs/terraform-provider-datadoggo/compare/v0.1.6...v0.1.7) (2026-06-19)


### Features

* add permissions for issues and pull requests in workflows ([#46](https://github.com/nguyenanhducs/terraform-provider-datadoggo/issues/46)) ([269bdbf](https://github.com/nguyenanhducs/terraform-provider-datadoggo/commit/269bdbfd34ba3b1467860ff9724d2e94651b6f4d))


### Bug Fixes

* harden retry, validation, and state reconciliation ([#53](https://github.com/nguyenanhducs/terraform-provider-datadoggo/issues/53)) ([8f0f79b](https://github.com/nguyenanhducs/terraform-provider-datadoggo/commit/8f0f79b5921dedf1fe44b985292937ef795237a1))

## [0.1.6](https://github.com/nguyenanhducs/terraform-provider-datadoggo/compare/v0.1.5...v0.1.6) (2026-05-04)


### Bug Fixes

* preserve explicit empty available_values through API round-trip ([#44](https://github.com/nguyenanhducs/terraform-provider-datadoggo/issues/44)) ([dc97cec](https://github.com/nguyenanhducs/terraform-provider-datadoggo/commit/dc97cec32ca8818e258e3dd31ad65993ef2a732b))
* support graph_size for list_stream cells ([#43](https://github.com/nguyenanhducs/terraform-provider-datadoggo/issues/43)) ([c2ddf5b](https://github.com/nguyenanhducs/terraform-provider-datadoggo/commit/c2ddf5bcca1faeebcedb51f9ac79416f8b84c2be))

## [0.1.5](https://github.com/nguyenanhducs/terraform-provider-datadoggo/compare/v0.1.4...v0.1.5) (2026-04-09)


### Bug Fixes

* resolve all bugs identified in security and correctness review ([#34](https://github.com/nguyenanhducs/terraform-provider-datadoggo/issues/34)) ([9387f89](https://github.com/nguyenanhducs/terraform-provider-datadoggo/commit/9387f8996bcf25d433c712a63987fe0d97fdba6f))

## [0.1.4](https://github.com/nguyenanhducs/terraform-provider-datadoggy/compare/v0.1.3...v0.1.4) (2026-03-16)


### Features

* rebrand provider from datadoggy to datadoggo ([#30](https://github.com/nguyenanhducs/terraform-provider-datadoggy/issues/30)) ([d343d3a](https://github.com/nguyenanhducs/terraform-provider-datadoggy/commit/d343d3a8971c068d8c4fdbad2f395dab6a4b3873))

## [0.1.3](https://github.com/nguyenanhducs/terraform-provider-datadoggo/compare/v0.1.2...v0.1.3) (2026-03-12)


### Features

* add cells.json fixture and update test to load from new path ([#26](https://github.com/nguyenanhducs/terraform-provider-datadoggo/issues/26)) ([083e51f](https://github.com/nguyenanhducs/terraform-provider-datadoggo/commit/083e51f2164cd6c446f15cd65dd5b772b476803b))


### Bug Fixes

* add newline at end of notebook_resource.go file ([#23](https://github.com/nguyenanhducs/terraform-provider-datadoggo/issues/23)) ([53cf3a6](https://github.com/nguyenanhducs/terraform-provider-datadoggo/commit/53cf3a69eab70815ab4d48901b8ea681c3ce0086))
* update path for loading cells.json fixture in unit test ([#28](https://github.com/nguyenanhducs/terraform-provider-datadoggo/issues/28)) ([c3edd7c](https://github.com/nguyenanhducs/terraform-provider-datadoggo/commit/c3edd7c17b8f35362d908ad8e2be20a62d52ba24))

## [0.1.2](https://github.com/nguyenanhducs/terraform-provider-datadoggo/compare/v0.1.1...v0.1.2) (2026-03-05)


### Features

* add release workflow ([#17](https://github.com/nguyenanhducs/terraform-provider-datadoggo/issues/17)) ([89426a2](https://github.com/nguyenanhducs/terraform-provider-datadoggo/commit/89426a2c8bc2a7c4b0eea0db884580026f666c84))

## [0.1.1](https://github.com/nguyenanhducs/terraform-provider-datadoggo/compare/v0.1.0...v0.1.1) (2026-03-05)


### Features

* add release please workflow ([#10](https://github.com/nguyenanhducs/terraform-provider-datadoggo/issues/10)) ([becd6ee](https://github.com/nguyenanhducs/terraform-provider-datadoggo/commit/becd6eee7cae3f79510c8032584c66f944104fe9))
* rename provider and resource to datadoggo ([#9](https://github.com/nguyenanhducs/terraform-provider-datadoggo/issues/9)) ([62a2a7a](https://github.com/nguyenanhducs/terraform-provider-datadoggo/commit/62a2a7a9d33973d6569a071c9c926d0054c1a1e4))


### Bug Fixes

* add id-token permission to release please workflow ([#12](https://github.com/nguyenanhducs/terraform-provider-datadoggo/issues/12)) ([dc53225](https://github.com/nguyenanhducs/terraform-provider-datadoggo/commit/dc53225171ec3acd6ab6ebf80cc91b448e7adc2c))
* add missing token configuration for release please action ([#11](https://github.com/nguyenanhducs/terraform-provider-datadoggo/issues/11)) ([3041995](https://github.com/nguyenanhducs/terraform-provider-datadoggo/commit/304199502b42d62f106ba3cbcab16a0af2eef74a))

## 0.1.0 (Unreleased)

FEATURES:

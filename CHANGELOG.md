# Changelog

## 1.0.0 (2026-12-10)


### Features

* adopt kit core packages and expand ecosystem support ([7870c02](https://github.com/hop-top/rsx/commit/7870c027b6e24e992e254dfa507312d71af19ab0))
* adopt kit v0.5.0-alpha.1 runtime and CLI conformance ([06aa177](https://github.com/hop-top/rsx/commit/06aa177ee6c29c6a73765ae803f3f599dfea29fe))
* **collect:** port collector onto kit repohost SPI for multi-host analysis ([0ca6c9f](https://github.com/hop-top/rsx/commit/0ca6c9fb7a33dc2a823bfe03c7cc5fe24a83c0a3))
* **compare:** flag cross-host comparisons in output ([6061ef1](https://github.com/hop-top/rsx/commit/6061ef1d8586aa01fe656c8aef9e4f12952c25ad))
* **github:** populate vulnerability counts from repository security advisories ([3af3020](https://github.com/hop-top/rsx/commit/3af3020f3c670f73463cbe764af24713b3eb2586))


### Bug Fixes

* analyze host-prefixed Go dependency refs in audit ([0762651](https://github.com/hop-top/rsx/commit/07626512b244b9addd45e120384cc760c2751ab8))
* **cli:** drop inert --offline global flag ([e2a7684](https://github.com/hop-top/rsx/commit/e2a7684dc53fa3349bbc2e7557edffb255f4e092))
* **cli:** honour --format across analyze, explain, compare, audit, policy, licensed, config, version ([5213496](https://github.com/hop-top/rsx/commit/5213496c88298d11c5670c02663152be22aec10f))
* **cli:** surface coded exit codes from error envelopes ([5e4d89d](https://github.com/hop-top/rsx/commit/5e4d89d655ca0432460c810841f388e59b3acc06))
* **collect:** drop fabricated signal constants, emit provenance evidence ([504c8d4](https://github.com/hop-top/rsx/commit/504c8d425bf4878d7c3712b7003b510e7b8ed08d))
* **collect:** stamp provenance on advisory evidence ([3144de0](https://github.com/hop-top/rsx/commit/3144de06cdacfe52d4f37b09297ee44b365a5152))
* **config:** make config path/paths report the chain Load consults ([29cf3eb](https://github.com/hop-top/rsx/commit/29cf3ebf205a710e2e8d8c97340acaf29cc22ea3))
* **config:** persist secret writes; stop swallowing token store errors ([17c8b74](https://github.com/hop-top/rsx/commit/17c8b7427c79cf6d4c82ff18d2c679783f132dd3))
* prevent analyze command from hanging indefinitely ([5251f41](https://github.com/hop-top/rsx/commit/5251f41c40afc494879471d226ca497bfef64e73))
* rename leaf --policy flag to --policy-profile ([394c4cb](https://github.com/hop-top/rsx/commit/394c4cbefffaff5e7a8595ba47476d7b4e192273))
* **score:** gate thresholds on raw scores, fold multipliers into overall ([8d8d0a7](https://github.com/hop-top/rsx/commit/8d8d0a728aa06785d86e8995ffb615351a808336))
* surface GitHub auth failures instead of degrading results ([45c174c](https://github.com/hop-top/rsx/commit/45c174c53404e35c3cea67f2801dbbcdd65abf4b))

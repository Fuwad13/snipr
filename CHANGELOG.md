# Changelog

## [1.3.0](https://github.com/Fuwad13/snipr/compare/v1.2.0...v1.3.0) (2026-12-25)


### Features

* add cache layer ([c4b5053](https://github.com/Fuwad13/snipr/commit/c4b50537b7582f5a702fd21a6992a3cfb5c63df4))
* add user_identity table ([7f518b0](https://github.com/Fuwad13/snipr/commit/7f518b0565b2f5215316e6fef547970cfc75f9d7))
* **analytics:** add time zones, comparison, splits and account breakdowns ([#8](https://github.com/Fuwad13/snipr/issues/8)) ([48959c6](https://github.com/Fuwad13/snipr/commit/48959c656b174a4d0fd843c9447e343733767aff))
* **clicks:** save each click's country, region and city ([#7](https://github.com/Fuwad13/snipr/issues/7)) ([5f30bda](https://github.com/Fuwad13/snipr/commit/5f30bda81848909f97322bb439983a1af8e82934))
* **httpx:** trust frontend-supplied client IP via shared proxy secret ([d88465e](https://github.com/Fuwad13/snipr/commit/d88465ed57dc0114c8f99d0baeea3f59c0204c4c))
* **links:** return total_clicks from GET /v1/links ([abcba02](https://github.com/Fuwad13/snipr/commit/abcba0235b50b9660d7fdee07c88a0d398a737be))


### Bug Fixes

* **api:** disable GET /v1/users endpoint ([596e794](https://github.com/Fuwad13/snipr/commit/596e7946e738a435ecfb31406a45cb9698e8bfad))
* **api:** fail fast on missing JWT secret or unreachable database ([0cf51f9](https://github.com/Fuwad13/snipr/commit/0cf51f90c1717ce3368043474b66f0cfc01580ce))
* **links:** serve redirects from cache and invalidate on change ([3d75c66](https://github.com/Fuwad13/snipr/commit/3d75c6668d6b24dd03542e55ca67054735c318e1))
* rename KeyNotFound error to ErrKeyNotFound ([5d31a13](https://github.com/Fuwad13/snipr/commit/5d31a13fbe6bdc58189a2f3825bb702f4ffea0cb))

## [1.2.0](https://github.com/Fuwad13/snipr/compare/v1.1.0...v1.2.0) (2026-11-27)


### Features

* **clicks:** implement click tracking and analytics endpoints ([7bf778c](https://github.com/Fuwad13/snipr/commit/7bf778cd28104ea276c1158eacb3b629f9742714))


### Bug Fixes

* fix deploy workflow again ([25bc56e](https://github.com/Fuwad13/snipr/commit/25bc56e6c74293386e26dccce2c658a8cfa9d729))
* fix deploy workflow again ([35a7594](https://github.com/Fuwad13/snipr/commit/35a7594348a757972bfc49f82c98f01f0356739d))
* fix deploy.yaml again ([9cebea0](https://github.com/Fuwad13/snipr/commit/9cebea0f8e718ab29ba49997bc71b4d865c1719f))
* fix error in deploy.yaml ([44f71a4](https://github.com/Fuwad13/snipr/commit/44f71a489dbf8183c29e93e1c2b65b13d7fa634f))
* use ClientIPFromXFF to get client's ip ([d476641](https://github.com/Fuwad13/snipr/commit/d476641ddfefd4c1abfc55138575dc8b6201a91d))

## [1.1.0](https://github.com/Fuwad13/snip/compare/v1.0.2...v1.1.0) (2026-11-26)


### Features

* add CI/CD deployement workflow ([617394d](https://github.com/Fuwad13/snip/commit/617394d766d25d168cd5f67f182b496c7c69a52b))


### Bug Fixes

* strip linebreak from ssh secret ([641d627](https://github.com/Fuwad13/snip/commit/641d627bca0de5578061eb339539a13e80fd1eea))

## [1.0.2](https://github.com/Fuwad13/snip/compare/v1.0.1...v1.0.2) (2026-11-26)


### Bug Fixes

* generate uuid in app logic ([bebcd7e](https://github.com/Fuwad13/snip/commit/bebcd7eabe1ecd7e177ea3e98db2d8ef47f09dd2))

## [1.0.1](https://github.com/Fuwad13/snip/compare/v1.0.0...v1.0.1) (2026-11-26)


### Bug Fixes

* remove default uuidv7 gen from db ([cad0f1d](https://github.com/Fuwad13/snip/commit/cad0f1d5e84d3e5ac0fc046180d12a33d908bf3c))

## 1.0.0 (2026-11-26)


### Features

* add expvar /debug/vars endpoint ([bd24560](https://github.com/Fuwad13/snip/commit/bd245607f4c55750c51f37a35a4ac23f4ad31f72))
* add fixed window algo ratelimiter ([d2caf89](https://github.com/Fuwad13/snip/commit/d2caf897d20824bbd641b8ae3919ab8a6d290f9e))
* add link, click table, make migration, generate new sql queries, refactor modules ([f8febe1](https://github.com/Fuwad13/snip/commit/f8febe1bda77e83831fb4989a6324b3d60434191))
* add release please actions workflow ([4a3abde](https://github.com/Fuwad13/snip/commit/4a3abde362ed4901bfc913e45fef986b600edd78))
* add sign-up and sign-in ([114c47d](https://github.com/Fuwad13/snip/commit/114c47dd5b5ae4ad002c3d744c9ec27c5ccb81ea))
* add structured logging ([2fd2e24](https://github.com/Fuwad13/snip/commit/2fd2e248738b4b26ba579072f32764dcb7f3f2e7))
* implement links handler, service, repository, and short code generation ([f4c9d9d](https://github.com/Fuwad13/snip/commit/f4c9d9d3ae0a6cc815ae1c2854140aaa1cac6c65))
* **users:** add initial version of user service and handlers ([46e28e5](https://github.com/Fuwad13/snip/commit/46e28e5f6722050c00b4de59b6ad37f3094e453c))


### Bug Fixes

* comment out unused functions ([06e6c48](https://github.com/Fuwad13/snip/commit/06e6c485a573f6ba47692a55462d8293255a95f3))
* fix typo in audit.yaml ([4106e66](https://github.com/Fuwad13/snip/commit/4106e66f2656a2f41d909180d784520c6551219e))

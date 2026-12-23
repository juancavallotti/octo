# Changelog

## [0.12.4](https://github.com/juancavallotti/octo/compare/v0.12.3...v0.12.4) (2026-12-23)


### Bug Fixes

* **orchestrator:** support pinning to runtimes 0.11.15 through 0.12.3 ([ad5dba3](https://github.com/juancavallotti/octo/commit/ad5dba3046d0faf43576f6510174fbffcf63641a))
* **orchestrator:** support pinning to runtimes 0.11.15 through 0.12.3 ([dd51131](https://github.com/juancavallotti/octo/commit/dd511313e4f2896843bd3fb7dcbe2cf80b90f677))

## [0.12.3](https://github.com/juancavallotti/octo/compare/v0.12.2...v0.12.3) (2026-12-23)


### Bug Fixes

* **deps:** build with Go 1.27.5 ([ec2a152](https://github.com/juancavallotti/octo/commit/ec2a152d484478290f978a70d20f4b91f4560a8f))
* **deps:** December security updates ([c37cea6](https://github.com/juancavallotti/octo/commit/c37cea687407525a5a6a624f9c5f9d7a492610ed))
* **deps:** update fumadocs and lucide-react ([25910f1](https://github.com/juancavallotti/octo/commit/25910f16d613e66e74c4d49a5eedf39f45fa4dab))
* **deps:** update Go modules ([53800ca](https://github.com/juancavallotti/octo/commit/53800cac794e8c745952fbb39268f57b2db41e5f))
* **deps:** update golang.org/x/net to v0.64.0 ([40d49d0](https://github.com/juancavallotti/octo/commit/40d49d0edc2ffe43bfcb7749c7b9a1e5e6f0c68f))
* **deps:** update Next.js to v16.5.3 ([790f6b9](https://github.com/juancavallotti/octo/commit/790f6b9592ec41c43f358b01dbddb3fb20a07400))

## [0.12.2](https://github.com/juancavallotti/octo/compare/v0.12.1...v0.12.2) (2026-12-10)


### Documentation

* document the ghcr.io copies of the released images ([7dd210e](https://github.com/juancavallotti/octo/commit/7dd210e2a2cee60584f31292a3a0c713b13dcba6))
* say where the ghcr copies start and what they do not cover ([1fd890f](https://github.com/juancavallotti/octo/commit/1fd890fdf2b0826cd614d27d7efb1a79256cb0cf))

## [0.12.1](https://github.com/juancavallotti/octo/compare/v0.12.0...v0.12.1) (2026-12-02)


### Features

* **ai:** memory classifier for agent user memory, with memory events ([#663](https://github.com/juancavallotti/octo/issues/663)) ([eeb4566](https://github.com/juancavallotti/octo/commit/eeb4566ca5561ebff9786c8729d97b9024ff59ca))

## [0.12.0](https://github.com/juancavallotti/octo/compare/v0.11.17...v0.12.0) (2026-11-28)


### ⚠ BREAKING CHANGES

* `$HTTPS_PORT` now moves the http connector's main listener to HTTPS instead of adding a second one. The chart's internal CA ClusterIssuer and trust Bundle default to per-release names (`<fullname>-<namespace>-internal-ca`), so an existing install mints a new internal CA on upgrade. Integration pods mount the CA bundle as a required volume and wait for trust-manager to publish it. Plain HTTP on the platform APIs is deprecated.

### Features

* **email:** IMAP/POP3 sources and fetch blocks, SMTP send ([#642](https://github.com/juancavallotti/octo/issues/642)) ([eed1b90](https://github.com/juancavallotti/octo/commit/eed1b9069bb983786477e0645ad5935a0866e416))
* HTTPS for the http connector and in-cluster HTTPS for deployments ([#644](https://github.com/juancavallotti/octo/issues/644)) ([c706201](https://github.com/juancavallotti/octo/commit/c706201935f73aeea01d224b70d353fe7b12417d))
* provider tools (server-side web search, fetch, code execution) for LLM blocks ([#639](https://github.com/juancavallotti/octo/issues/639)) ([0bb59d3](https://github.com/juancavallotti/octo/commit/0bb59d3152bc264afc894242243ca66554b3a59e))


### Bug Fixes

* **deps:** move cel-go to its cel.dev/cel-go module path ([6a71b44](https://github.com/juancavallotti/octo/commit/6a71b44fd511d990a2ce11ff41d0fc54347c8a33))
* **deps:** update Go modules ([c7eadb2](https://github.com/juancavallotti/octo/commit/c7eadb2667e071cf76f39b950869763e6bfab32c))
* **deps:** update npm dependencies ([a2b9a50](https://github.com/juancavallotti/octo/commit/a2b9a50f03749bd27426d2964f3ebfe3a498309b))
* internal TLS needs runtime 0.12.0 ([#661](https://github.com/juancavallotti/octo/issues/661)) ([592d7ab](https://github.com/juancavallotti/octo/commit/592d7ab3d68e476548711047b539e7baab8e55ff))
* **runtime:** start a source connector in invoke mode when a block needs it ([#643](https://github.com/juancavallotti/octo/issues/643)) ([25ad1d9](https://github.com/juancavallotti/octo/commit/25ad1d9f11d62fad4b58ab05ded3f1dbbd816447))

## [0.11.17](https://github.com/juancavallotti/octo/compare/v0.11.16...v0.11.17) (2026-11-12)


### Features

* **odoo:** add Odoo connector for Odoo 19 (JSON-2) and Odoo 18 (JSON-RPC) ([#614](https://github.com/juancavallotti/octo/issues/614)) ([2586ad9](https://github.com/juancavallotti/octo/commit/2586ad9693407811fe0031831f16e69a856d8871))


### Bug Fixes

* **ci:** package the desktop app on macos-15 ([#617](https://github.com/juancavallotti/octo/issues/617)) ([6279e8e](https://github.com/juancavallotti/octo/commit/6279e8eaa71dd447093978e433996c105f951b15))
* **deps:** update dependency fumadocs-core to v16.18.1 ([#612](https://github.com/juancavallotti/octo/issues/612)) ([d7abb1f](https://github.com/juancavallotti/octo/commit/d7abb1faa392a1a759919e7ecc4b11753f15d2e8))
* **deps:** update dependency fumadocs-mdx to v15.5.0 ([#613](https://github.com/juancavallotti/octo/issues/613)) ([956bcc3](https://github.com/juancavallotti/octo/commit/956bcc3e709ea2b9c2a1f0f90e33c384654293f7))
* **deps:** update dependency next to v16.4.5 ([#603](https://github.com/juancavallotti/octo/issues/603)) ([397017a](https://github.com/juancavallotti/octo/commit/397017acaa1f0eee1326f11a0560eac583df27ed))
* **deps:** update go toolchain directive to v1.27.4 [security] ([#619](https://github.com/juancavallotti/octo/issues/619)) ([dd495bb](https://github.com/juancavallotti/octo/commit/dd495bb90fdfc3ea6e0d01b634985cd8ee1432d9))
* **deps:** update module github.com/go-jose/go-jose/v4 to v4.1.9 ([#604](https://github.com/juancavallotti/octo/issues/604)) ([fa265c2](https://github.com/juancavallotti/octo/commit/fa265c26005c5f69f0814065741f1d53c66ab4f3))
* **deps:** update module github.com/prometheus/client_model to v0.6.3 ([#605](https://github.com/juancavallotti/octo/issues/605)) ([5e98370](https://github.com/juancavallotti/octo/commit/5e98370f018838a158721207750328ff70335f43))
* **deps:** update module github.com/spf13/pflag to v1.1.0 ([#606](https://github.com/juancavallotti/octo/issues/606)) ([5e8e094](https://github.com/juancavallotti/octo/commit/5e8e0947d6dca21f473c72bdfa16a495851a20d4))
* **deps:** update module golang.org/x/crypto to v0.59.0 [security] ([#620](https://github.com/juancavallotti/octo/issues/620)) ([963c7fe](https://github.com/juancavallotti/octo/commit/963c7fe45e956da9c4bf834a737d89e58d70cb42))

## [0.11.16](https://github.com/juancavallotti/octo/compare/v0.11.15...v0.11.16) (2026-11-08)


### Features

* **agent:** act in the caller's environment ([999eeb2](https://github.com/juancavallotti/octo/commit/999eeb2a26902967433b69564c2eb88c0b7b0c02))
* **agent:** tell Dr. Octo which environment he is in ([c0d668f](https://github.com/juancavallotti/octo/commit/c0d668f68196cc9869dd7aa5bcba299d228bf88d))
* **api:** forward X-Octo-Environment to the platform ([ba51702](https://github.com/juancavallotti/octo/commit/ba51702cc48754f6971e3d1010cbeb67e5248f51))
* **api:** list environments ([c66789b](https://github.com/juancavallotti/octo/commit/c66789bbf4cd3c13c1f2f689597c01ef3dfa60eb))
* **authz:** read environment claims into the principal ([e4a7c25](https://github.com/juancavallotti/octo/commit/e4a7c2532a1ac4988b4b7bca8ed07f1a45e2f991))
* **desktop:** pin a folder to the environment it came from ([733c8c3](https://github.com/juancavallotti/octo/commit/733c8c3d32a48c53f8be18f7142030c3d0c8c587))
* environments (10/10) — promote versions between environments ([6312cc1](https://github.com/juancavallotti/octo/commit/6312cc1e860e3d855946fbd01cff5cbb1f67603f))
* **helm:** admit environments' routes to the chart's Gateway ([76530de](https://github.com/juancavallotti/octo/commit/76530deeb2c0ff6bc1f75df670010e623ef42c75))
* **helm:** cluster RBAC for environment namespaces ([ab055f9](https://github.com/juancavallotti/octo/commit/ab055f9d8edd36171d3bc0f1edc2af06fdd4724f))
* **iam:** bind API keys to one environment ([5da6768](https://github.com/juancavallotti/octo/commit/5da67684ce272117baf0db8e59523c1bf971793c))
* **iam:** bind machine tokens to one environment ([03107a5](https://github.com/juancavallotti/octo/commit/03107a500a6d4618ea0154d65ed5697e6e8d78b8))
* **iam:** grant roles per environment ([2145ff9](https://github.com/juancavallotti/octo/commit/2145ff92fc6569b0e92cf5f7c22b076756772d87))
* **mcp:** an environment argument on the tools, and list_environments ([afb59bc](https://github.com/juancavallotti/octo/commit/afb59bcdd4c173741403a78f92604c969e179b59))
* **observability:** authorize requests in the environment they name ([c86bfd0](https://github.com/juancavallotti/octo/commit/c86bfd0e730827a27c2bf742bc49d272a5de3633))
* **observability:** keep a watch's topic actions in its environment ([0a9b2f6](https://github.com/juancavallotti/octo/commit/0a9b2f615940d2fb09de6c63df2852eae6d2ccd2))
* **observability:** read telemetry and watches in the request's environment ([4f7b81a](https://github.com/juancavallotti/octo/commit/4f7b81a9cd2c25aa752569af185f6cdae3b0fbc0))
* **octopaas:** act in an environment ([f90b1b3](https://github.com/juancavallotti/octo/commit/f90b1b334f9b1f883d3d971c2958e8681eb72f0e))
* **octopaas:** mark the default environment, and save it by the platform's name ([5620541](https://github.com/juancavallotti/octo/commit/562054170235337a4325c2937d801e6b5cb0b795))
* **octopaas:** push a pulled folder back where it came from ([225b51f](https://github.com/juancavallotti/octo/commit/225b51ff52bacc8e7ff827fb7ac027ea9bfe024f))
* **orchestrator:** authorize requests in the environment they name ([107824d](https://github.com/juancavallotti/octo/commit/107824d80e2bafba8d1ee84d03061868c2323f34))
* **orchestrator:** confine by-id access to the request's environment ([154a351](https://github.com/juancavallotti/octo/commit/154a351646f2ac7b926f9f36588571bc917c381c))
* **orchestrator:** environment CRUD ([ddcf1b9](https://github.com/juancavallotti/octo/commit/ddcf1b92811be52c26afd683c5663f5e5f86f0a7))
* **orchestrator:** keep environments registered and sweep each one ([bf28961](https://github.com/juancavallotti/octo/commit/bf28961170b35e950e4146fceff77d1706f59ecc))
* **orchestrator:** list and create in the request's environment ([0583cf1](https://github.com/juancavallotti/octo/commit/0583cf1a3c8c7fe9ef8443950123f54bdafda987))
* **orchestrator:** list only the environments the caller can act in ([7f24f40](https://github.com/juancavallotti/octo/commit/7f24f4002f8862ae494e58cc17f95a189439b81e))
* **orchestrator:** mint a deployment's token for the environment it runs in ([999d07d](https://github.com/juancavallotti/octo/commit/999d07ddb3203300ff305eef39a1a73a2330fedc))
* **orchestrator:** promote a version into another environment ([f0e2491](https://github.com/juancavallotti/octo/commit/f0e2491d0a90c81ba72bfae534f195950116ad65))
* **orchestrator:** provision and remove environment namespaces ([72e41fd](https://github.com/juancavallotti/octo/commit/72e41fdd1fe6e1318b1bd7c26c765a1b4ee5af42))
* **orchestrator:** run workloads in the environment's namespace ([95223aa](https://github.com/juancavallotti/octo/commit/95223aa53ad04f0209eb2c2bf09b57312f744348))
* **platform:** a richer environment switcher ([b02f1df](https://github.com/juancavallotti/octo/commit/b02f1df57559bfc26bb57b19e88e3353a123ba52))
* **platform:** environment switcher in the top bar ([c314311](https://github.com/juancavallotti/octo/commit/c31431144f9796532db8a524465f584d5a49aaf0))
* **platform:** environments admin page ([1fffe39](https://github.com/juancavallotti/octo/commit/1fffe395709fdb97ddf28f3be9f76ba208a59d15))
* **platform:** forward the environment to Dr. Octo and to MCP calls ([f5ae1e0](https://github.com/juancavallotti/octo/commit/f5ae1e0466352295d43bbb83c774ca1475f2c69d))
* **platform:** judge roles in the chosen environment ([b7150f1](https://github.com/juancavallotti/octo/commit/b7150f1800d2ddf554db162c70904500fc1bb7c1))
* **platform:** let Dr. Octo take you to another environment ([beddf49](https://github.com/juancavallotti/octo/commit/beddf494d97c8c6eeafe8774c1e05d06d59079fe))
* **platform:** MCP environments as a tool argument ([e18058e](https://github.com/juancavallotti/octo/commit/e18058ee3c9027a3e4401812d00c18e8a224bff6))
* **platform:** name the caller's environment on every call ([a957a17](https://github.com/juancavallotti/octo/commit/a957a176f34275c187d6b96e9a09f90a4182476e))
* **platform:** name the environment in the page's address ([7b440f6](https://github.com/juancavallotti/octo/commit/7b440f61cc8a47e3942848edfd2f692c35e5b8aa))
* **platform:** per-environment roles in People, keys bound to the environment ([dfc8c28](https://github.com/juancavallotti/octo/commit/dfc8c28ef004b8024457b8e359ed5c083dd44a78))
* **platform:** Promote in the integration actions ([ca0d98b](https://github.com/juancavallotti/octo/commit/ca0d98bae1b93dbf35f3fa2f71b6af135192aef5))
* **schema:** scope platform data to an environment ([6eadce0](https://github.com/juancavallotti/octo/commit/6eadce04ac7bae2add764f7c88eac7fa83776788))
* **schema:** stamp telemetry with its deployment's environment ([a0187b2](https://github.com/juancavallotti/octo/commit/a0187b28e284b683294c3cb3c0b53a27447b707e))
* **sidecars:** send the dev run's environment with bundle pulls ([d38cbe6](https://github.com/juancavallotti/octo/commit/d38cbe66fe321cfb787dc97d2403b58b4bdf9e5f))
* **standalone:** environment picker in the Platform window ([d7ecf69](https://github.com/juancavallotti/octo/commit/d7ecf693dedc4a4eadbe3247b1f4260a2595b6b1))
* **standalone:** mark the default environment with a pill ([66212bd](https://github.com/juancavallotti/octo/commit/66212bde1964de6ff4f225bcf8ecf5c22b10868b))
* **standalone:** pick the environment from the folder menu ([2b15aba](https://github.com/juancavallotti/octo/commit/2b15aba4a3465ce737df47aa2ee069193f7c0f33))
* **standalone:** the folder menu's environment as the Platform's chip ([6d83fdd](https://github.com/juancavallotti/octo/commit/6d83fddf59681f6b6c3fe90f40b6aaf98f121745))


### Bug Fixes

* **agent:** stop naming the default environment, and scope the MCP claim ([adb7c4d](https://github.com/juancavallotti/octo/commit/adb7c4d887d962ecc29ddeee680ee03a37084193))
* **ci:** check the octopaas tag locally and against the release commit ([c2ece76](https://github.com/juancavallotti/octo/commit/c2ece7657e87b9405c3cad7109628f48e389d2c6))
* **ci:** tag the octopaas module on every release ([a0a37d1](https://github.com/juancavallotti/octo/commit/a0a37d1382ab95d9b69a9eb455d99baea3b89d28))
* **ci:** tag the octopaas module on every release ([b34965c](https://github.com/juancavallotti/octo/commit/b34965cfc1204e5554363e9eebf2ced75edcb12d))
* confine every spelling of an id, and deployments with no row ([04a03a9](https://github.com/juancavallotti/octo/commit/04a03a99659b0f0712f511bf5a370f82c910f4ca))
* **deps:** update module github.com/klauspost/compress to v1.20.2 [security] ([#584](https://github.com/juancavallotti/octo/issues/584)) ([996d74a](https://github.com/juancavallotti/octo/commit/996d74a626003d140d91b140916700314d5bb0c7))
* **desktop:** act in the environment the window shows, and keep checks in order ([8899e8c](https://github.com/juancavallotti/octo/commit/8899e8cced97bf9b93aa4178e5acddb91e80785d))
* do not tell an unauthenticated caller which environments exist ([6c7aee5](https://github.com/juancavallotti/octo/commit/6c7aee5e10d6dcf64fc0c5903a4aa2d76d00f80b))
* **helm:** name cluster-scoped environment RBAC by release namespace ([7e2e096](https://github.com/juancavallotti/octo/commit/7e2e096efceb4474d96e1250002ffd125012fe62))
* **iam:** report a deleted environment as one, and scope the default fully ([7bcdae5](https://github.com/juancavallotti/octo/commit/7bcdae5d4210010f5ff0db4a2b91cadd74fdf777))
* **observability:** keep watches and pod stats to their environment ([cdd36aa](https://github.com/juancavallotti/octo/commit/cdd36aa2a55dc3b5298776d97ddfbd3c96e5a8fd))
* **octopaas:** a blank environment names nothing ([1497436](https://github.com/juancavallotti/octo/commit/1497436dfff7d4d19ba3dc9821e57c24297554eb))
* **octopaas:** name the default environment when asked for it ([a97bd57](https://github.com/juancavallotti/octo/commit/a97bd570bb70991a4b0b86c20d08a75f7b4587a3))
* **octopaas:** save a chosen default environment by name ([1814697](https://github.com/juancavallotti/octo/commit/18146974b9022c5487688f5232134a8b1f6f5da2))
* **octopaas:** say where an API key acts, and why a key was refused there ([072d1c3](https://github.com/juancavallotti/octo/commit/072d1c31d9ef571c71006a28efcad44162a15841))
* **orchestrator:** check a namespace's workloads against the namespace that is there ([ab136d1](https://github.com/juancavallotti/octo/commit/ab136d149124573adf05620599cae1728ad2dd8a))
* **orchestrator:** default the Gateway's namespace to the release namespace ([6b85385](https://github.com/juancavallotti/octo/commit/6b8538567cf0a09d815931f20d705f507d068e36))
* **orchestrator:** delete an environment's row first, and own only our namespaces ([537fd79](https://github.com/juancavallotti/octo/commit/537fd798dde64dfbd9eaabf2ddd1600574ad331b))
* **orchestrator:** keep deployment slugs unique per environment ([dab429b](https://github.com/juancavallotti/octo/commit/dab429b6a3720e25c5c9b9c21abfc2501ffa8e99))
* **orchestrator:** keep Dr. Octo in the default environment ([885036c](https://github.com/juancavallotti/octo/commit/885036c89224c35d421a473bdf010f6bf69ddf3d))
* **orchestrator:** lock the version a promotion copies ([0688e2a](https://github.com/juancavallotti/octo/commit/0688e2ac2301b2cd626deade6b6410a70102e41e))
* **orchestrator:** name an environment's RoleBindings after the role they grant ([7df96fd](https://github.com/juancavallotti/octo/commit/7df96fd0591a11b20430e9bf317e43aa98f03d2e))
* **orchestrator:** read a deployment's status in its own environment ([e4a0e1f](https://github.com/juancavallotti/octo/commit/e4a0e1fcb868e6aa26e0ec8c1d745e0fad65e276))
* **orchestrator:** resolve an environment before locking the informer cache ([77e9212](https://github.com/juancavallotti/octo/commit/77e9212d4b2c53bdc69ca85dbec99027e9baed34))
* **orchestrator:** resync environments and their copied secrets every pass ([f196ced](https://github.com/juancavallotti/octo/commit/f196cedd5258392ca4a02b9c1b2aebe6df7608d3))
* **orchestrator:** run dev runs only of the request's environment ([0499dc5](https://github.com/juancavallotti/octo/commit/0499dc508e68c12bf31206db1d4004f6215bed53))
* **orchestrator:** say which tag conflict a promotion hit ([9f35739](https://github.com/juancavallotti/octo/commit/9f357398e1d9c8c3a3b0e151a6f88dcaec0081b5))
* **orchestrator:** sweep without waiting forever on one environment's caches ([347c9f1](https://github.com/juancavallotti/octo/commit/347c9f1446d7f148f4094d3bc142b369747196cc))
* **platform:** a switcher that is shown, labelled and heard when it matters ([8037066](https://github.com/juancavallotti/octo/commit/80370664cf7acc7975498cbfec620a8f66a0ab38))
* **platform:** hold a message for a run begun in another environment ([d3ed6d2](https://github.com/juancavallotti/octo/commit/d3ed6d2817bd09c21ad09fcc24104b907edfc534))
* **platform:** ignore a link to an environment that does not exist ([7e5e648](https://github.com/juancavallotti/octo/commit/7e5e64887ea74d71e4d1028c8de43878a3cbe519))
* **platform:** keep the admin section out of the selected environment ([1c978b5](https://github.com/juancavallotti/octo/commit/1c978b51ca1b71a6df5d3d2bd89bc6db9358ebd0))
* **platform:** keep the environment in filtered pages' addresses ([e6aac15](https://github.com/juancavallotti/octo/commit/e6aac152e386acb0bd6c8475b71c6903e459b4dd))
* **platform:** list the API keys of the environment you work in ([e5c0b84](https://github.com/juancavallotti/octo/commit/e5c0b8483878bcee7b9a7907f1189288797e9ba3))
* **platform:** open the environment menu below its chip ([0d2cd07](https://github.com/juancavallotti/octo/commit/0d2cd073c05c52d773e745aa9ccb223a736c75ba))
* **platform:** per-environment roles that save what they say ([a994cc7](https://github.com/juancavallotti/octo/commit/a994cc7f4f9380a6797a3c6e0ba40d75e2fd17ba))
* **platform:** read an environment's roles as its own entry only ([8cc43ce](https://github.com/juancavallotti/octo/commit/8cc43ce2ab86b6776447e1c7014b57065c26e737))
* **platform:** say when opening a promoted version fails ([b5196ae](https://github.com/juancavallotti/octo/commit/b5196ae76252344282d58a397cc9442f63d6e8a1))
* **platform:** show a refused promotion as a warning callout ([18a44ef](https://github.com/juancavallotti/octo/commit/18a44efe648e920d3b62fa7cfaf9b30188881a4e))
* **platform:** show environment errors as a warning callout ([772e245](https://github.com/juancavallotti/octo/commit/772e2457ea85c2c1826ae4b202a91169051714a5))
* **platform:** spell out how Dr. Octo reaches another environment ([8a1a71e](https://github.com/juancavallotti/octo/commit/8a1a71e50a81f0689633216411b9a66de7df2250))
* **platform:** start an environment edit from what is saved ([d6edb23](https://github.com/juancavallotti/octo/commit/d6edb23e337e23fbb7e176a2317e532487494a3b))
* **platform:** tell Dr. Octo how to reach the default environment ([143d2c4](https://github.com/juancavallotti/octo/commit/143d2c44d4f41ab4f643bcc5204a58f9afd5a681))
* **platform:** the environment switcher in the editor too ([97d00b9](https://github.com/juancavallotti/octo/commit/97d00b9656248d2cbf686272844b528e9c119ba3))
* remember only environments that exist ([2802906](https://github.com/juancavallotti/octo/commit/2802906cbbcb077d61ccedc106f10cfb29af9dc3))
* **standalone:** say when a switch of installation or environment is refused ([f7d8c16](https://github.com/juancavallotti/octo/commit/f7d8c1653e7548e4569e3eec9be5d271e392dd6c))


### Refactoring

* **orchestrator:** convert the create request to an Input directly ([ac77b1a](https://github.com/juancavallotti/octo/commit/ac77b1abbb94f6889334ab95c818b5c0fbb556b3))


### Documentation

* **desktop:** environments in the Platform window ([3aad8bf](https://github.com/juancavallotti/octo/commit/3aad8bfc9d8e7e11c922b9473264d0495495d3a0))
* environments for Dr. Octo and the platform MCP ([ec64b85](https://github.com/juancavallotti/octo/commit/ec64b859f1cc8941a4c8747994bd2d32eda9b5e7))
* **mcp:** environments as a tool argument ([b4bbff3](https://github.com/juancavallotti/octo/commit/b4bbff3812c81070bf8b9b16551687a5380d50e8))
* **octopaas:** working in an environment ([6e3ff47](https://github.com/juancavallotti/octo/commit/6e3ff47bdd041eb48626ed317395fdfec4f60651))
* **platform:** choosing an environment per request ([84a9e55](https://github.com/juancavallotti/octo/commit/84a9e55c8fcc6e99cc1835af9354fd687991beb2))
* **platform:** Dr. Octo answers only the default environment's alerts ([5b2161d](https://github.com/juancavallotti/octo/commit/5b2161db79ffe01eedf79f69851ca6b510736930))
* **platform:** Dr. Octo is told the environment ([394b1b1](https://github.com/juancavallotti/octo/commit/394b1b1faff99d039140b4b9273847e3b16e03b6))
* **platform:** environment-bound tokens and keys ([0a29ed0](https://github.com/juancavallotti/octo/commit/0a29ed0913734726c15b72ddf1a1b891ec119fb1))
* **platform:** environments ([d06b30f](https://github.com/juancavallotti/octo/commit/d06b30f564eb01cbda48203006f7a4ecad077b97))
* **platform:** promoting versions between environments ([a31039e](https://github.com/juancavallotti/octo/commit/a31039e8f12a2957e1ce6441c57fb2fa6779d61f))
* **platform:** roles per environment ([ee29881](https://github.com/juancavallotti/octo/commit/ee2988114a9045398b2549be297f8f24423c6e79))
* **platform:** the admin pages belong to no environment ([19aaac7](https://github.com/juancavallotti/octo/commit/19aaac7697fdd84683c40e52ce1912c04250586c))
* **platform:** what an environment does not isolate ([9d1cc83](https://github.com/juancavallotti/octo/commit/9d1cc83bccfe43d73e4fb776f112c9a270e674c7))
* **platform:** what belongs to an environment ([c38d37a](https://github.com/juancavallotti/octo/commit/c38d37a95e84c30325a52a40c4c7764785ddabae))

## [0.11.15](https://github.com/juancavallotti/octo/compare/v0.11.14...v0.11.15) (2026-11-03)


### Features

* a test run older than the last rollout is stale ([390071e](https://github.com/juancavallotti/octo/commit/390071eba445b25cb55fc4c57f2bc10761626ccc))
* **api:** relay runtime pins, runtimes, upgrades and test runs ([1969ba6](https://github.com/juancavallotti/octo/commit/1969ba6c2f3b341b363e01674c9edce945959d3a))
* **iam:** a CI/CD or operator key may deploy with the basic identity ([f3ec65d](https://github.com/juancavallotti/octo/commit/f3ec65db0c0c1cc20932e75eb9c012f5cc3da8fb))
* **iam:** a key-only CI/CD role ([7a99429](https://github.com/juancavallotti/octo/commit/7a994295ebfb8638e2123cba87fd8b5f6c8fa533))
* **iam:** a key's token carries only the roles its owner still reaches ([62e43f5](https://github.com/juancavallotti/octo/commit/62e43f5817c111cf745d0f521122003d9e557c06))
* **iam:** api keys carry their own roles and a chosen expiry date ([ce2c2cb](https://github.com/juancavallotti/octo/commit/ce2c2cb831301ce1d4e460d8adda9a928d7a4fd6))
* **mcp:** delete a flow's test suite with delete_file ([58ae0d3](https://github.com/juancavallotti/octo/commit/58ae0d3fa336eeb290e06aeb1f109e0814555ae6))
* **mcp:** delete a flow's test suite with delete_file ([7a21532](https://github.com/juancavallotti/octo/commit/7a2153210fe377d62239eec46c12b98e39fe7853))
* **octopaas:** explain a scoped key's refusal ([364a586](https://github.com/juancavallotti/octo/commit/364a586c01fc482214ea5402ac48644fff50a7b7))
* **octopaas:** outdated deployments, test runs and runtime pins ([ccd817f](https://github.com/juancavallotti/octo/commit/ccd817f0696281f053ac559b7892862644aa1bb9))
* **octopaas:** outdated deployments, test runs and runtime pins from the CLI and public API ([11f0b5f](https://github.com/juancavallotti/octo/commit/11f0b5ff6229ce8e7b24125ae8e8376d852e20d6))
* **orchestrator,observability:** admit the CI/CD role where shipping needs it ([76cf8cb](https://github.com/juancavallotti/octo/commit/76cf8cb49da22644424c51e2dd502855112ef02b))
* **orchestrator:** GET /upgrades ([a563efa](https://github.com/juancavallotti/octo/commit/a563efa9a864052ea9d69c86e113927e55314ab0))
* **orchestrator:** pin a deployment's runtime ([90a1e25](https://github.com/juancavallotti/octo/commit/90a1e252821e952969afa46888da71b1aabb84b5))
* **orchestrator:** recognise stored test suites with projectfile.IsSuite ([4d84017](https://github.com/juancavallotti/octo/commit/4d84017be0baf9580e41108dda8f72cb1d34a3b0))
* **orchestrator:** report the version a deployment runs by id ([9654aa7](https://github.com/juancavallotti/octo/commit/9654aa7ba0fde0c4bee66d7134272407edcd33ba))
* **orchestrator:** run a deployment's test suites as a Job ([9eb2b7d](https://github.com/juancavallotti/octo/commit/9eb2b7d141becc74ced279fda86facb1855b5156))
* **orchestrator:** runtimes to pin to, and pinned deployments in upgrades ([d8f2d71](https://github.com/juancavallotti/octo/commit/d8f2d714de5c607334be061006d9a6872112b213))
* pin only to supported runtime releases ([f8ddf34](https://github.com/juancavallotti/octo/commit/f8ddf3488a484ac6c461e7055e4d893d2fe19b52))
* **platform:** a clearer version menu in the rollout dialog ([c19c4d3](https://github.com/juancavallotti/octo/commit/c19c4d3cfc62ea46a8c75f38413a4daa3a86454c))
* **platform:** a hover card for each key role ([20161af](https://github.com/juancavallotti/octo/commit/20161af6af7c23a08942b96a868383b5a007076d))
* **platform:** explain key roles and clear expired keys ([b48d73f](https://github.com/juancavallotti/octo/commit/b48d73f66c4d7725bc83cdb4598f29a818af4797))
* **platform:** label the runtime dropdown ([44f91b3](https://github.com/juancavallotti/octo/commit/44f91b3389f38ce78241bf503c7f12a48987fa5b))
* **platform:** offer the CI/CD role on a new key ([862dd5b](https://github.com/juancavallotti/octo/commit/862dd5b2c536cc98f1f05a3bc07b7b656b74eced))
* **platform:** one kind of picker for version and runtime ([49a6f16](https://github.com/juancavallotti/octo/commit/49a6f162ae61c541e791ef713ca7be7350c6aa40))
* **platform:** pick a deployment's runtime when deploying and rolling out ([8a2f7da](https://github.com/juancavallotti/octo/commit/8a2f7daeae05c7eca4fa359810c004edd38181a5))
* **platform:** pinned deployments on the upgrades page and dashboard ([e17fbb6](https://github.com/juancavallotti/octo/commit/e17fbb6f57469ea4e7c592029e2f0e265095ccdc))
* **platform:** runtime versions as pills on the upgrades page ([ca00496](https://github.com/juancavallotti/octo/commit/ca0049670b43b281dee89095cc54530da635841f))
* **platform:** scope and date a new API key ([deb3a5f](https://github.com/juancavallotti/octo/commit/deb3a5faf0a72c21bcb64d1e84fd290aab3f85a1))
* **platform:** test & roll out ([48e6834](https://github.com/juancavallotti/octo/commit/48e6834eecf7f3c8c3de1475270e2fa616fb7d21))
* **platform:** test & upgrade all, and the editor on a failing run ([41acd7b](https://github.com/juancavallotti/octo/commit/41acd7b0bb312528318db032fe1534357882c491))
* **platform:** upgrade notice on the dashboard ([29f43a8](https://github.com/juancavallotti/octo/commit/29f43a89daf4d1739a488e3fbd6dcdf020387fd7))
* **platform:** upgrades page ([5d025a0](https://github.com/juancavallotti/octo/commit/5d025a0fda443ab4043cf270cec85e188db81521))
* restricted API keys with per-key roles, dated expiry and a CI/CD role ([f08c94d](https://github.com/juancavallotti/octo/commit/f08c94d63b0d92ef95d5664253d9cbd2e12cd42c))
* **runtime:** ship dolphin in the standalone runtime image ([817acad](https://github.com/juancavallotti/octo/commit/817acad871e85ddfea66f9c62085f95690db84d8))
* **standalone:** show progress on the restart-to-update button ([38f1d1e](https://github.com/juancavallotti/octo/commit/38f1d1eae7eb6bde38458a989048eae1a670e806))
* **standalone:** show progress on the restart-to-update button ([1e4cc80](https://github.com/juancavallotti/octo/commit/1e4cc808048fef23d5aa75ecce304979b0296f90))


### Bug Fixes

* **api:** relay iam's reason for a 403 ([ee9dee8](https://github.com/juancavallotti/octo/commit/ee9dee8a10760e156a174ebcf35b2a1b1170a616))
* **deps:** update module golang.org/x/net to v0.62.0 [security] ([45ab796](https://github.com/juancavallotti/octo/commit/45ab796ec534546f911f46cbe9fa56d02726f83d))
* **deps:** update module golang.org/x/net to v0.62.0 [security] ([0b0f425](https://github.com/juancavallotti/octo/commit/0b0f42549bcfa2303ec687a62a3315305f7259d9))
* **deps:** update module golang.org/x/text to v0.41.0 [security] ([282095d](https://github.com/juancavallotti/octo/commit/282095df723f878fa9471e4074617bfce97c93fa))
* **deps:** update module golang.org/x/text to v0.41.0 [security] ([a9b3fc8](https://github.com/juancavallotti/octo/commit/a9b3fc8f09a8d7011f3a5842c8093f299cb9a5f2))
* **deps:** update pnpm to v10.34.5 [security] ([a377669](https://github.com/juancavallotti/octo/commit/a377669135bae06ed09c6de8d72acde9eac55889))
* **deps:** update pnpm to v10.34.5 [security] ([ac163ed](https://github.com/juancavallotti/octo/commit/ac163ed12063447cb707afbc08d94f2deb04c263))
* **iam:** roles are not a ladder ([3f81451](https://github.com/juancavallotti/octo/commit/3f81451a4d434dea80c1d804e920b190906c5d69))
* key rules, schema guard and CLI hint per the PR review ([451f978](https://github.com/juancavallotti/octo/commit/451f97826c0290af193f7e5f816584cbcb079526))
* **mcp:** refuse delete_file when a suite file name is ambiguous ([c5cac29](https://github.com/juancavallotti/octo/commit/c5cac29105384492b5498749bd515f5f7c292f4d))
* **octopaas:** upgrade commands per the CodeRabbit review ([6a11675](https://github.com/juancavallotti/octo/commit/6a116757be43ace67f4cb3e112eede2a9089a934))
* **octopaas:** upgrades leave the version to the platform ([3659a5b](https://github.com/juancavallotti/octo/commit/3659a5bacb35bed41dd7fab3359eee38b88a916c))
* **orchestrator,observability:** confine CI/CD to rolling out ([8b69c80](https://github.com/juancavallotti/octo/commit/8b69c805dccff82bf4ded0c6e9983463cf960999))
* **orchestrator:** a rollout without a version keeps the one it runs ([cf3b756](https://github.com/juancavallotti/octo/commit/cf3b756a75efc6169563871a6aecff4c4757c8f8))
* **orchestrator:** commit the test pod output fixtures ([5573bd0](https://github.com/juancavallotti/octo/commit/5573bd066624a308ead6684798f47d315e52c938))
* **orchestrator:** report iam's refusal to lend an identity as a 403 ([0b2711c](https://github.com/juancavallotti/octo/commit/0b2711ce68c2ec0b5f09d83280a25902b27eefdc))
* **orchestrator:** test runs per the CodeRabbit review ([338d59f](https://github.com/juancavallotti/octo/commit/338d59f756d6b4046e2b0a508b16207b0a6296ea))
* **orchestrator:** trim a requested runtime pin before validating it ([d773267](https://github.com/juancavallotti/octo/commit/d773267c8dc22e0e283dc029858692ff0e0589e0))
* **platform:** keep polling a test run after repeated identical failures ([5ccc24d](https://github.com/juancavallotti/octo/commit/5ccc24dcc0054d8403062afa0e792356cfca33f1))
* **platform:** keep upgrade rows in name order across polls ([73acaf9](https://github.com/juancavallotti/octo/commit/73acaf900f02fff0dea3d380a14483ed4330e157))
* **platform:** key expiry dates and role descriptions per the PR review ([65abd6d](https://github.com/juancavallotti/octo/commit/65abd6d68c23dff3bd548d10b1365fe741ea8c3b))
* **platform:** key roles are facets, not a ladder ([2169e62](https://github.com/juancavallotti/octo/commit/2169e625b982dbba440bf74cf190c9d3e252638f))
* **platform:** report a partial bulk delete of expired keys ([f8dcb4d](https://github.com/juancavallotti/octo/commit/f8dcb4d57db997bfb2d87cbc05e4fb3c1bbc95ed))
* **platform:** roll out opens on the deployed version ([d994b17](https://github.com/juancavallotti/octo/commit/d994b175afa06dde73d8ee23a87b670e1c0af88d))
* **platform:** test & upgrade all tests pinned deployments without upgrading them ([af12e40](https://github.com/juancavallotti/octo/commit/af12e402f43b02d5cbdcb4798887da06d9f180f4))
* **platform:** the version menu floats over the dialog instead of being clipped by it ([c37c274](https://github.com/juancavallotti/octo/commit/c37c274d9c5e85527e84e3642728aefa2276fbe3))
* **platform:** upgrades page per the CodeRabbit review ([367aec4](https://github.com/juancavallotti/octo/commit/367aec44ae725d5b4765ecaeac3bee385eb6f09e))


### Refactoring

* **iam:** one containment rule for roles ([3d661b5](https://github.com/juancavallotti/octo/commit/3d661b53ed03128a862c92d9726ca6d544cd6428))
* **orchestrator:** own runtime-behind on deployment responses ([28da5a7](https://github.com/juancavallotti/octo/commit/28da5a71f6a8632cad2373fccd707d4c12f5e1b4))
* **platform:** the upgrade row's run verdict helpers in their own module ([6c3485c](https://github.com/juancavallotti/octo/commit/6c3485c9bf72160bd9e255bc232c8e6dfb31b4fa))


### Documentation

* a deployment outlives whoever deployed it ([e259031](https://github.com/juancavallotti/octo/commit/e2590317909c46dfa7af30e00ed2452ef2b52c46))
* CI/CD keys are broad today, narrower ones are planned ([19b5c1e](https://github.com/juancavallotti/octo/commit/19b5c1e93dee17a8f89de38f226317c758d45629))
* **editor:** a keyboard shortcuts page ([1676375](https://github.com/juancavallotti/octo/commit/1676375fa32aafb0b87ebdd776f0de85cacb63dc))
* go to the end of an agreed plan and gate PRs on an e2e test plan ([2ca4264](https://github.com/juancavallotti/octo/commit/2ca42643f6bf1b3de4a2a683f03cc12a73065058))
* go to the end of an agreed plan, gate PRs on an e2e test plan ([a73dcff](https://github.com/juancavallotti/octo/commit/a73dcffca96e78aa5f05658463dee8d957bf8976))
* key rules per the CodeRabbit review ([ccfe8d3](https://github.com/juancavallotti/octo/commit/ccfe8d3a1fd71684bfa74d5b415a484c936c3879))
* **octopaas:** a CI/CD key may roll out and upgrade ([adae2c4](https://github.com/juancavallotti/octo/commit/adae2c45ffd2733d1aab953f8514207df8bab637))
* **octopaas:** upgrading needs a signed-in session, not an API key ([df36409](https://github.com/juancavallotti/octo/commit/df36409dd4ee625570f9664ea9cddc087c4b181d))
* pinning a deployment's runtime ([5859de3](https://github.com/juancavallotti/octo/commit/5859de379e1daba4a9681bbfeeb7b21b32ae3fe7))
* **platform:** retake the platform screenshots against the current UI ([c5264a2](https://github.com/juancavallotti/octo/commit/c5264a28429ef9d77208b9ca311eff30cdccca61))
* **platform:** show the Platform services check ([14c3bd7](https://github.com/juancavallotti/octo/commit/14c3bd77a4573a661193093d413036b4e7c32587))
* point Renovate troubleshooting at the Mend job logs ([03fd853](https://github.com/juancavallotti/octo/commit/03fd8534db46a54d32d37b3a90d8a095ea23a5b9))
* refresh platform screenshots and add a keyboard shortcuts page ([f39c830](https://github.com/juancavallotti/octo/commit/f39c830c07273093f123cb9d0e7d6a888f080c14))
* restricted API keys for CI ([3d35b97](https://github.com/juancavallotti/octo/commit/3d35b97209b95b1082ebd3cc791af2fb5201ba5d))
* retake the API keys screenshot with scoped keys ([355e91f](https://github.com/juancavallotti/octo/commit/355e91fd935dbf6d22028d6a99f0a9c9e11d0df9))
* retake the rollout dialog screenshots with the new pickers ([42190da](https://github.com/juancavallotti/octo/commit/42190dadaf10f5928812c5a5738bdda3fd0d4dae))
* runtime upgrades and test runs ([4cb973e](https://github.com/juancavallotti/octo/commit/4cb973eb4682414a94f7cea496e57326765f3ff0))
* say how to tell Renovate is actually running ([74f4664](https://github.com/juancavallotti/octo/commit/74f46645c379c1d47dd54ca8032e54ac17fd73f6))
* screenshots of runtime pinning and the pill styling ([ba7023f](https://github.com/juancavallotti/octo/commit/ba7023f2728bb4ebc91d226db507c293f4a29f96))
* screenshots of the upgrade flow ([882ce4e](https://github.com/juancavallotti/octo/commit/882ce4ebf0f067c18b116218f59d51a807bf447d))
* upgrades from the CLI and the public API ([29310e2](https://github.com/juancavallotti/octo/commit/29310e21561451bfa4026ac40e530f65d4a5d0cf))
* what the CI/CD role can and cannot do ([03fed33](https://github.com/juancavallotti/octo/commit/03fed3346368582d65fda6f49129d84208eb0d57))

## [0.11.14](https://github.com/juancavallotti/octo/compare/v0.11.13...v0.11.14) (2026-11-03)


### Features

* **editor:** give a test input a raw body with a content type ([1873c63](https://github.com/juancavallotti/octo/commit/1873c63b0ddc31f76000e8ddc07e472bb27cbd36)), closes [#163](https://github.com/juancavallotti/octo/issues/163)
* **mcp:** accept a contentType on invoke_flow ([e6eb106](https://github.com/juancavallotti/octo/commit/e6eb106caba3a7cf9302b7d19ec3737b81de2af2)), closes [#163](https://github.com/juancavallotti/octo/issues/163)
* **mcp:** serve the 2026-07-28 protocol on MCP SDK v2 ([fe5836c](https://github.com/juancavallotti/octo/commit/fe5836cb787fcc39f0d122a3c69a706622bc22ee))
* **mcp:** serve the 2026-07-28 protocol on MCP SDK v2 ([3de1f4e](https://github.com/juancavallotti/octo/commit/3de1f4e418d2dfe54644c31e031ebea0a9fdfe7d))
* **orchestrator:** list snapshots without their definitions ([1912dad](https://github.com/juancavallotti/octo/commit/1912dadc4f5576ebcf6982cec011915acf154df9))
* **platform:** a loading-state pattern for data the page fetches ([7156516](https://github.com/juancavallotti/octo/commit/71565161c1a80979e8a5f91650b3d8f3926fcb19))
* **platform:** All and Running as smart folders, and a search over the tree ([13fdafc](https://github.com/juancavallotti/octo/commit/13fdafc161fb61934cc957e2bd1b0accacc40698))
* **platform:** show the integrations manager loading instead of empty ([d3972c8](https://github.com/juancavallotti/octo/commit/d3972c8e58d19cddb3bdc5261462317e722ccbfb))
* **run-host:** pass a raw body's content type to octo invoke ([9f82157](https://github.com/juancavallotti/octo/commit/9f82157899b2da94a755d7fab4962f58c602e0d4)), closes [#163](https://github.com/juancavallotti/octo/issues/163)
* **runtime:** report each flow's queue depth and capacity ([8bf0709](https://github.com/juancavallotti/octo/commit/8bf0709e3b490237340a3e4720a8b68ae68b00b7)), closes [#191](https://github.com/juancavallotti/octo/issues/191)
* **runtime:** warn when a flow's workers exceed a connector's capacity ([9eef217](https://github.com/juancavallotti/octo/commit/9eef217a514e8e216bf162defb122ccf86843279))
* **runtime:** warn when a flow's workers exceed a connector's capacity ([d73d5ee](https://github.com/juancavallotti/octo/commit/d73d5ee91243a4ec7286fd40268bffff0e9e4902)), closes [#194](https://github.com/juancavallotti/octo/issues/194)
* **slack:** add a Socket Mode source ([f04972c](https://github.com/juancavallotti/octo/commit/f04972c4b3f635ebf5c4cb5329a5c3a41766ad32))
* **slack:** add a Socket Mode source ([f98df17](https://github.com/juancavallotti/octo/commit/f98df178d732dcb0603a6dc8ab590c0777d7d527))
* **slack:** parse form-encoded slash commands and interactivity in verify ([974030f](https://github.com/juancavallotti/octo/commit/974030ff1247393b62b8badd4eb61cbd7a5ad421))
* thread invoke --content-type through run-host, MCP and the editor ([49144ee](https://github.com/juancavallotti/octo/commit/49144ee1b6d5b27766c675de83573c7ee2c614e9))


### Bug Fixes

* **deps:** lift vulnerable indirect dependencies ([f32204e](https://github.com/juancavallotti/octo/commit/f32204e413d6c290ceb418a28c6316eaeb90cb02))
* **deps:** minor and patch sweep across the workspace ([1a192d7](https://github.com/juancavallotti/octo/commit/1a192d74a6e7b22ce884869756a3b781711bcae2))
* **deps:** upgrade Electron to 44.10.1 ([727cfac](https://github.com/juancavallotti/octo/commit/727cfac967aa2a90ab0785f25762d0b36c1a1689))
* **deps:** upgrade go-jose to v4.1.8 ([4678bb3](https://github.com/juancavallotti/octo/commit/4678bb3d7e3b8dd0823201b9c99b890a0c04ed3d))
* **deps:** upgrade next-auth to 5.0.0-beta.32 ([fd2ca5a](https://github.com/juancavallotti/octo/commit/fd2ca5a3b5cd7bed6eead26329c6148d84c5b589))
* **deps:** upgrade Next.js to 16.4.4 ([904705a](https://github.com/juancavallotti/octo/commit/904705a38e9e3e4ea7b0f90ebf7505332b784fc8))
* **deps:** upgrade the MCP SDK to 1.32.2 ([a01c6d0](https://github.com/juancavallotti/octo/commit/a01c6d07b87721e9e5a4ab3eaa8d56833f39354b))
* mark the sample webhook secret as a sample, and upgrade go-jose ([1f716d8](https://github.com/juancavallotti/octo/commit/1f716d867dfea2dc3e72de4d12b5a55f720e42ae))
* **octopaas:** read the newest version's definition on its own ([ac86e5e](https://github.com/juancavallotti/octo/commit/ac86e5e966d755ca2532d8bb12b5bb978e88b56c))
* **orchestrator:** refuse redirects from iam when minting machine tokens ([efe435f](https://github.com/juancavallotti/octo/commit/efe435ff440a2f1d9bc10f340e3d2af579a1ec51)), closes [#474](https://github.com/juancavallotti/octo/issues/474)
* **platform:** advertise the sign-in scopes to MCP clients ([4ef72b2](https://github.com/juancavallotti/octo/commit/4ef72b210dae5e38d2dd44f3fd30ec75dcfb615a))
* **platform:** advertise the sign-in scopes to MCP clients ([0fdbb0b](https://github.com/juancavallotti/octo/commit/0fdbb0b9661fbde832add4b73521b833132475a4))
* **platform:** announce loading to screen readers, and open a folder before adding to it ([cd46445](https://github.com/juancavallotti/octo/commit/cd46445bff46f6b2658214a0321f3991049a0348))
* **platform:** offer the duration histogram by a name the stats store holds ([e7db8dc](https://github.com/juancavallotti/octo/commit/e7db8dcd7bec5d8b4c642984bfd5cd36acde06c2))
* **platform:** offer the duration histogram by a name the stats store holds ([87a86b4](https://github.com/juancavallotti/octo/commit/87a86b48470843e03c0b01a03be050f3c4b810b0))
* **platform:** read no deployments as none on an install without a cluster ([dfc3437](https://github.com/juancavallotti/octo/commit/dfc343751b0481eba35624f4fb41d2cd0171fc19))
* **platform:** say when a tag's definition could not be read ([9ba5c7b](https://github.com/juancavallotti/octo/commit/9ba5c7b6503259a625aa7d627b854580d2600996))
* **platform:** start the smart folders closed, and remember them opened ([a1fac82](https://github.com/juancavallotti/octo/commit/a1fac82003f0499493d4211cc2d29abe37952a0e))
* refuse redirects on the iam mint and refresh clients ([c37dc59](https://github.com/juancavallotti/octo/commit/c37dc59b494b40deed8b5261bb03f69ac776ad17))
* **runtime:** address review on queue gauges and trace capture ([32a7d89](https://github.com/juancavallotti/octo/commit/32a7d895215edf5365fcfeeab6e572632af41fe0))
* **runtime:** drop oversized trace variables one at a time ([efe3dac](https://github.com/juancavallotti/octo/commit/efe3dac8b16e568d01e20db07d78a67153473aff)), closes [#515](https://github.com/juancavallotti/octo/issues/515)
* **runtime:** ignore unrelated writes in directories --watch observes ([9878922](https://github.com/juancavallotti/octo/commit/9878922982b5c92217495dd4842015593bf69c5f))
* **runtime:** label a flow's source by its type in the capacity warning ([ad9a545](https://github.com/juancavallotti/octo/commit/ad9a54524f8f6e9c238a74b9e0340ca6be88e1e5)), closes [#194](https://github.com/juancavallotti/octo/issues/194)
* **runtime:** observability — per-variable trace caps, error series, queue depth ([20eb7af](https://github.com/juancavallotti/octo/commit/20eb7af2e586a912178c424f9b2ed6334b9ccf57))
* **runtime:** pre-create one error series per flow ([3e350d0](https://github.com/juancavallotti/octo/commit/3e350d0b5d3b49865bced33a01292acbd5f4c5c2)), closes [#441](https://github.com/juancavallotti/octo/issues/441)
* **runtime:** refuse redirects when renewing the pod's iam token ([3576521](https://github.com/juancavallotti/octo/commit/35765219a914425c49fe478a2c4b022421005f74)), closes [#474](https://github.com/juancavallotti/octo/issues/474)
* **runtime:** reload only for resources the running config read ([7d54ca4](https://github.com/juancavallotti/octo/commit/7d54ca41ec7686c619583bbba84e09468070a807))
* **runtime:** stop --watch reloading on its own output ([6f40ea5](https://github.com/juancavallotti/octo/commit/6f40ea53cd0af295ba9b30506fd5c9cc7c435ec0))


### Performance

* **platform:** compose page loads server-side; one integrations tree with smart folders ([c97add5](https://github.com/juancavallotti/octo/commit/c97add593bed697d6d3fae84f0501c1a819e02b8))
* **platform:** list every deployment in one call ([9db4552](https://github.com/juancavallotti/octo/commit/9db4552ee90cca0bdf52241a8cc53b69fce22cfe))
* **platform:** load the detail pane's first view in one action ([96e8e3d](https://github.com/juancavallotti/octo/commit/96e8e3d870d7697a33663110069e3fc666c53795))
* **platform:** load the integration tree in one server action ([23ff330](https://github.com/juancavallotti/octo/commit/23ff33052a577f2f02b54929e1916bee51f0d53d))
* **platform:** one action per poll on a deployment's metrics page ([b6fade3](https://github.com/juancavallotti/octo/commit/b6fade341766bfa8bd851df82d84092cfb857281))
* **platform:** open an integration in the editor in one action ([ea12e17](https://github.com/juancavallotti/octo/commit/ea12e17ab87f3ed50567084475a8bbeb8372fdf6))
* **platform:** read every deployment's sparkline in one action ([9bc7ab3](https://github.com/juancavallotti/octo/commit/9bc7ab3280bafd4ff25f675f4b7b1dc01d9d6cae))


### Refactoring

* **mcp:** key run namespaces on the caller, not the MCP session ([c1a58ee](https://github.com/juancavallotti/octo/commit/c1a58ee8920df8db080ce8e47a29cd5faf3aeda9))
* **platform:** fold folders and integrations into one tree ([7db2da1](https://github.com/juancavallotti/octo/commit/7db2da1259e895037f94eda0303d67d829fb8ae9))


### Documentation

* describe the workers-over-capacity startup warning ([1886a68](https://github.com/juancavallotti/octo/commit/1886a688e01e333937a60fd17f9a0a3a3418efd1)), closes [#194](https://github.com/juancavallotti/octo/issues/194)
* document raw bodies for invoke_flow and editor test inputs ([2597460](https://github.com/juancavallotti/octo/commit/25974608c79b2a1c147464a790ea7e7839e01604)), closes [#163](https://github.com/juancavallotti/octo/issues/163)
* document Slack slash commands and add a slash-command sample ([84e874c](https://github.com/juancavallotti/octo/commit/84e874c18c04fedd3fae5a3b3c11d5c46da016ff)), closes [#118](https://github.com/juancavallotti/octo/issues/118)
* document the Slack Socket Mode source ([d590116](https://github.com/juancavallotti/octo/commit/d5901162c6c895cf4181c32c765d09696b4f7ed9))
* **mcp:** per-caller isolation and one client per local server ([7146aed](https://github.com/juancavallotti/octo/commit/7146aed25e8138769db176fa6f8a32d5994de8ac))
* **orchestrator:** describe snapshot summaries by what they hold ([c5fa310](https://github.com/juancavallotti/octo/commit/c5fa310a9237336f93b4aee173085fd01a61d2be))
* reply to Slack slash commands later through response_url ([9998606](https://github.com/juancavallotti/octo/commit/99986065dfbfe14149c8dbce6489b5ec43534b3e)), closes [#118](https://github.com/juancavallotti/octo/issues/118)
* **samples:** use the octo CLI in sample run instructions ([d2ff4b7](https://github.com/juancavallotti/octo/commit/d2ff4b78fba3593ace6bd6bf77841b4417ea23c4))
* **samples:** use the octo CLI in sample run instructions ([1bf477e](https://github.com/juancavallotti/octo/commit/1bf477eeb536479c89aaf05424fb73920a6fcfc9)), closes [#519](https://github.com/juancavallotti/octo/issues/519)
* **samples:** use the octo CLI in the slash-command sample's run instructions ([000effa](https://github.com/juancavallotti/octo/commit/000effa7b861d9301ba14a62b6ff01036c6bb2b8))
* **samples:** use the octo CLI in the Socket Mode sample's run instructions ([cb794ec](https://github.com/juancavallotti/octo/commit/cb794ec5c8f3359dc68a2f3cc7098890c632e4a8))

## [0.11.13](https://github.com/juancavallotti/octo/compare/v0.11.12...v0.11.13) (2026-10-23)


### Bug Fixes

* **deps:** build with Go 1.27.3 for CVE-2026-111943 ([bdc6ac1](https://github.com/juancavallotti/octo/commit/bdc6ac1bdac65a74ad8b3be16dc0124535e92538))
* **deps:** build with Go 1.27.3 for CVE-2026-111943 ([ff885db](https://github.com/juancavallotti/octo/commit/ff885dba58ea957d2e4856f2d51c6a4916188ec8))

## [0.11.12](https://github.com/juancavallotti/octo/compare/v0.11.11...v0.11.12) (2026-10-21)


### Features

* **desktop:** bundle octopaas ([fae3814](https://github.com/juancavallotti/octo/commit/fae3814ad2cc5f9499147e3bcf4558d58d97a6f2))
* **desktop:** link a folder to its integration, and a Projects folder ([b91e2f4](https://github.com/juancavallotti/octo/commit/b91e2f40564927e5f6939dd035c015851766a146))
* **desktop:** load the installations at startup ([cd7c881](https://github.com/juancavallotti/octo/commit/cd7c8811e9795255ce99246768144bdfffc8cf57))
* **desktop:** platform bridge and window ([ecdef04](https://github.com/juancavallotti/octo/commit/ecdef04845651e423b3b8bdf4e89be60117e013b))
* **desktop:** Platform menu ([bbf0db4](https://github.com/juancavallotti/octo/commit/bbf0db4d194a3849f0b69ca75d5941ea658e0cad))
* **desktop:** run octopaas per profile from the main process ([f2fb240](https://github.com/juancavallotti/octo/commit/f2fb240f3770f4a707d48377bfd9ac1348b09087))
* **desktop:** switch installations and sign in from the Platform menu ([426a604](https://github.com/juancavallotti/octo/commit/426a6041404ac7ab0faf9af9dbb592ad82ef25e4))
* **desktop:** track how a folder stands against its integration ([078b877](https://github.com/juancavallotti/octo/commit/078b877a9ae4ff6c3deb0f799924e48706a2b5b8))
* **desktop:** work with the platform from Octo Desktop through octopaas ([4e42b89](https://github.com/juancavallotti/octo/commit/4e42b895dc4a416c4ecdf4dc266b54480f7a6b7e))
* **editor:** groups, row actions and icons in the WorkspacePicker ([39180f2](https://github.com/juancavallotti/octo/commit/39180f27936accb586c8eb4ad10643f6fcbbd924))
* **editor:** WorkspacePicker takes several actions, badges and an icon ([40c91e2](https://github.com/juancavallotti/octo/commit/40c91e2fa665a2d31ff4c1c115a383ea54f54e55))
* **standalone:** the cloud profile's integrations in the folder picker ([6ce4353](https://github.com/juancavallotti/octo/commit/6ce43537e49e437e59bc0c711843d6644d9e1069))
* **standalone:** the platform in the editor's header ([6a33b90](https://github.com/juancavallotti/octo/commit/6a33b90109e13757e85a9cd916901c38c5144e9a))
* **standalone:** the Platform window follows the current installation ([62a44d1](https://github.com/juancavallotti/octo/commit/62a44d15f4d47252dd6e0ce9971e608a6a424911))
* **standalone:** the Platform window's page ([f9cb462](https://github.com/juancavallotti/octo/commit/f9cb462025c72a16621967603a06a61cd01c2bfd))


### Bug Fixes

* **desktop:** decode CLI output as a stream, and survive a child that skips its input ([1ea359b](https://github.com/juancavallotti/octo/commit/1ea359b4ee5770a4416d92cf99f6aa291a50ef23))
* **desktop:** include the octopaas taskfile so desktop:dev resolves its build ([69dfa2b](https://github.com/juancavallotti/octo/commit/69dfa2bc4f109dbfe064dee281125f64843d4ca9))
* **desktop:** read the integration's timestamp before a pull, and report sync failures ([ffd7d8b](https://github.com/juancavallotti/octo/commit/ffd7d8bfb2ee876aadffa6005f30abddb9a044b7))
* **desktop:** remove a profile without a confirmation flag octopaas lacks ([8afe2ec](https://github.com/juancavallotti/octo/commit/8afe2ecad80f7c96756e7c1c1b8549ac4576662a))
* **editor:** keep the env panel's name field narrow ([2ce85e5](https://github.com/juancavallotti/octo/commit/2ce85e5cd057e45e41274e04d87437e6ab180dcb))
* **octopaas:** keep a pulled bundle's manifest in .octo/ ([a84c469](https://github.com/juancavallotti/octo/commit/a84c469ce3a045d5001fe700b7ddf40f8c7d8b80))
* **octopaas:** push a listed resource inside a hidden folder ([88d2fa6](https://github.com/juancavallotti/octo/commit/88d2fa67f9b0dcacec20c38e3996ab8e6d2219b3))
* **octopaas:** push a pulled folder as it is on disk ([76302b5](https://github.com/juancavallotti/octo/commit/76302b5675a4bda0c11562149661f4a09145ee25))


### Refactoring

* **desktop:** share exec and ensureSaved ([0247d74](https://github.com/juancavallotti/octo/commit/0247d748e6847ad2d4aa7d65862fe4c9a126c861))
* **standalone:** drop the platform chip and the Push button ([97f3075](https://github.com/juancavallotti/octo/commit/97f307571fa7562fd2acb004a4bac41ae1e493c7))
* the public API is part of every install, with no switch ([2227302](https://github.com/juancavallotti/octo/commit/22273023b7ed69308aaa3ce6fd46b318eb8ae121))
* the public API is part of every install, with no switch ([e86890e](https://github.com/juancavallotti/octo/commit/e86890e9c349fd9d6a56bedd31a044602071a47b))


### Documentation

* **helm:** the public API is always deployed, but only published with ingress ([7915acf](https://github.com/juancavallotti/octo/commit/7915acf5c1d7d91e6c384f9e30925b7b3c3a3acb))
* Octo Desktop and the platform ([b356f57](https://github.com/juancavallotti/octo/commit/b356f579d7f9dd9a37c5f372ace9337302509be8))
* the running-flows prompt belongs to the server restart ([095bf14](https://github.com/juancavallotti/octo/commit/095bf1473275979acba4fe62f3fad71bdea02d38))

## [0.11.11](https://github.com/juancavallotti/octo/compare/v0.11.10...v0.11.11) (2026-10-20)


### Features

* **api:** answer a failed relay with a 502 that names nothing internal ([957cba9](https://github.com/juancavallotti/octo/commit/957cba9599e269a876482ba39891529421f78fae))
* **api:** authenticated gateway skeleton ([eba49b8](https://github.com/juancavallotti/octo/commit/eba49b87132a57f651118a0a05f42c2940968143))
* **api:** integrations, files and resources routes ([f750f81](https://github.com/juancavallotti/octo/commit/f750f815960606d6a2f6756f6cc899b38a94cc52))
* **api:** serve the identity provider's discovery documents ([de089f3](https://github.com/juancavallotti/octo/commit/de089f3c9f635db79caf468df8bc51ed7fc2966c))
* **api:** serve the OpenAPI description at /openapi.yaml ([18ff9ad](https://github.com/juancavallotti/octo/commit/18ff9ad1533c8efa9c4ba18072a3a86f803d1b5f))
* **api:** stream a pod's log over server-sent events ([4d45428](https://github.com/juancavallotti/octo/commit/4d45428e0fd3de0978fa49b7c2c46409512768c9))
* **api:** tell a caller who they are at GET /v1/me ([fd8b3b2](https://github.com/juancavallotti/octo/commit/fd8b3b2496c391c195e282a0896e246c9c31c990))
* **api:** versions, deployments and logs routes ([f7b0d91](https://github.com/juancavallotti/octo/commit/f7b0d912af6af792803381eca8cde0cb6d5c20fa))
* **helm:** publish the public API on api.{domain} ([17adb95](https://github.com/juancavallotti/octo/commit/17adb95cc43446fcc609e9806c1d1191bad08320))
* **httpclient:** rest-stream reads a response line by line into a sub-flow ([4f7d49a](https://github.com/juancavallotti/octo/commit/4f7d49afb6cc065175b7e4429c2733ea848d9441))
* **iam:** exchange an API key for a platform JWT at POST /auth ([34cd76f](https://github.com/juancavallotti/octo/commit/34cd76f9281aeeb0fa26682db1bf1cb472262356))
* **octopaas:** API client over every public route ([4c002fc](https://github.com/juancavallotti/octo/commit/4c002fc22642720780a2fc2e9edbb9a2284afd29))
* **octopaas:** deploy what you see when no version is named ([3bf909d](https://github.com/juancavallotti/octo/commit/3bf909dfb35ebf99870853dc40a2c447735d164f))
* **octopaas:** deployments, logs and a raw API escape hatch ([45daa21](https://github.com/juancavallotti/octo/commit/45daa21295e70f9d403453deeef910f061a9e098))
* **octopaas:** integrations, files, resources and versions ([ba8479f](https://github.com/juancavallotti/octo/commit/ba8479ffef260c3c2adf05dbbc706dc33f7d3731))
* **octopaas:** module skeleton, config and profiles ([ab3f244](https://github.com/juancavallotti/octo/commit/ab3f244ab729406c20cb4a30c33ca0ce36be13f0))
* **octopaas:** notice new releases and upgrade in place ([c14c51d](https://github.com/juancavallotti/octo/commit/c14c51de940aad21155e73cfe1cca436b3350675))
* **octopaas:** sign in with DCR from the API's URL alone ([3ea82c9](https://github.com/juancavallotti/octo/commit/3ea82c958547bdef7b0b25fda16ac63c2f9c656d))
* **octopaas:** sign in, check who you are, manage profiles ([0054d7a](https://github.com/juancavallotti/octo/commit/0054d7abcc95230803448fc35bbc3f803acc66d1))
* **octopaas:** the octopus, spinners and tables ([c782989](https://github.com/juancavallotti/octo/commit/c782989f65b2ce892ecd8e18826be4e996b808f8))
* **orchestrator:** list deployments across integrations ([2c07928](https://github.com/juancavallotti/octo/commit/2c07928c0bcfb0f8d344d6a69c20c623305dfb5b))
* **terraform:** DNS and release wiring for the public API ([f4ff248](https://github.com/juancavallotti/octo/commit/f4ff248ee21de7a182f12aaf6e182d1c9dbfc19b))


### Bug Fixes

* **api:** document log levels in the case observability stores them ([9602cfc](https://github.com/juancavallotti/octo/commit/9602cfca0d622bf07845028f7b2b188b5bd43953))
* **api:** rebuild the deploy settings like every other body ([0d30dec](https://github.com/juancavallotti/octo/commit/0d30dec469d2fdfdfaf65ef49f7ffb101a2fd867))
* **api:** validate scale counts and declare every failure the routes return ([9e692f0](https://github.com/juancavallotti/octo/commit/9e692f0fedd72993d65469d04ba5314ece615f0c))
* **editor:** account for rest-stream in CEL scope and trace classes ([34822c8](https://github.com/juancavallotti/octo/commit/34822c8c9b2b6360fae0f19802a7a73325db0d69))
* **helm:** keep the editor's static IP off the API's Ingress ([a3f4221](https://github.com/juancavallotti/octo/commit/a3f4221056c292cc0c8db9d499789b71f89e77aa))
* **httpclient:** rest-stream ends cleanly only on its own deadline ([b04e0e0](https://github.com/juancavallotti/octo/commit/b04e0e0024776175527b76a6ff11f268af6f9d62))
* **httpclient:** rest-stream restores its line variable however the stream ends ([b7e3cbf](https://github.com/juancavallotti/octo/commit/b7e3cbf5f1f2c9c36fd401bb442925dd60019c6e))
* **iam:** a token exchanged for an API key cannot manage keys ([77fb693](https://github.com/juancavallotti/octo/commit/77fb693566a5738199cf5b61fe8c9cb27dcda02d))
* **iam:** a token exchanged for an API key cannot mint a machine token ([95447f9](https://github.com/juancavallotti/octo/commit/95447f9df8351821857f0c6c19b29627622dbc20))
* **iam:** accept a bare-origin audience with or without its trailing slash ([4aa29fb](https://github.com/juancavallotti/octo/commit/4aa29fbd7ff8349f8f4f902bf61a73f508d65213))
* **octopaas:** a rollout is done when the old pods are gone ([a68409b](https://github.com/juancavallotti/octo/commit/a68409b80f73ac78670ecb701621b24754ef118f))
* **octopaas:** address review on sessions, pulls, imports, follow and docs ([4c1ae24](https://github.com/juancavallotti/octo/commit/4c1ae24a4b7ba2e5e79ddbd03dd1edd7ff18a51d))
* **octopaas:** examples that run as written, and [] for no logs ([4796955](https://github.com/juancavallotti/octo/commit/4796955dcc30028a4c3d4076394a7b50e81a5a0d))
* **octopaas:** no -H shorthand for api --content-type ([e1b9060](https://github.com/juancavallotti/octo/commit/e1b9060495055bd9c3bd5eafc875625fdd4341cf))
* **octopaas:** show the sign-in link the way gh does ([39c26b9](https://github.com/juancavallotti/octo/commit/39c26b9ff9469c3ff0e9d3a5e22382fc6899a2d5))


### Refactoring

* **iam:** move API keys from the orchestrator into iam ([2a18463](https://github.com/juancavallotti/octo/commit/2a1846325465ecd2d0a9b5fd96c2f5b6370ef89b))
* **platform:** manage API keys through iam ([8acf30f](https://github.com/juancavallotti/octo/commit/8acf30f2fc11d4dbfb259723490f60d1cc554007))


### Documentation

* API keys are iam's, and authenticate through its exchange ([104e4a2](https://github.com/juancavallotti/octo/commit/104e4a271dd6ded6214e62b73d60c18162de863d))
* GET /deployments in the module table, and comments that hold ([75357ad](https://github.com/juancavallotti/octo/commit/75357adc8bfae4b1fa48a2dc95e8f0b94cc1a322))
* octopaas CLI ([bc042c3](https://github.com/juancavallotti/octo/commit/bc042c34a7adcbdcb30c777a2fd6a9b4ed2a6991))
* the public API, and rest-stream for Dr. Octo ([dc5d2e7](https://github.com/juancavallotti/octo/commit/dc5d2e726a0258160b6c0cc34f69f5c3276ab1a8))
* users and API keys are no longer the orchestrator's in the diagram ([f7830fa](https://github.com/juancavallotti/octo/commit/f7830fadde25a329dea24b638385c3be065c99f4))

## [0.11.10](https://github.com/juancavallotti/octo/compare/v0.11.9...v0.11.10) (2026-10-18)


### Features

* **desktop:** add View → Terminal and New Terminal to the menu ([2055ba2](https://github.com/juancavallotti/octo/commit/2055ba24ff9e1575b2d0b21a5c711e6b993c4601))
* **desktop:** build, run, stop, list and push folder containers ([85c5cdb](https://github.com/juancavallotti/octo/commit/85c5cdb1f33766209b7f7701cd0d4b6ba0dc02fc))
* **desktop:** container window and menu ([11fff12](https://github.com/juancavallotti/octo/commit/11fff120230381c85b4979885c6110f0a828e040))
* **desktop:** detect whether docker is installed and running ([8c828ed](https://github.com/juancavallotti/octo/commit/8c828ed12d2712701eac40c5be133fc5a0c0e843))
* **desktop:** generate a container build context from the open folder ([58c7823](https://github.com/juancavallotti/octo/commit/58c78236ea0a998d11d159c790b0e2fd88fbefa1))
* **desktop:** list runtime base-image versions ([fd0429a](https://github.com/juancavallotti/octo/commit/fd0429aeece0da3734324f17b35a489517eb3187))
* **desktop:** package, run and push the folder as a container ([2c57e88](https://github.com/juancavallotti/octo/commit/2c57e882ed1584a63fe7a4825efea798d5594405))
* **desktop:** run shell sessions over node-pty with octo on PATH ([e717ea2](https://github.com/juancavallotti/octo/commit/e717ea20efc5a4791765fcbcfba2f161ddf12e11))
* **editor:** add an optional terminal capability with a Terminal console tab ([7be8992](https://github.com/juancavallotti/octo/commit/7be89928a70bbe5b24685eaa11467554e7d04895))
* **editor:** file picker counts and in-place rename ([78c21e8](https://github.com/juancavallotti/octo/commit/78c21e831c42a2133a74860526ca08d0be86788b))
* **editor:** rename config files in place, from the bar or any row ([c99a87e](https://github.com/juancavallotti/octo/commit/c99a87e3ed7c9d0842ba20edc20cfe8e9ec922de))
* **editor:** show each file's connectors, env and resources in the file picker ([6244578](https://github.com/juancavallotti/octo/commit/62445787f1994404f9a129a57c2ff2ece71e5371))
* integrated terminal in Octo Desktop ([b023581](https://github.com/juancavallotti/octo/commit/b023581be5115b21f046868c70fac1d8c6a887da))
* **standalone:** supply the desktop terminal to the editor ([15c5344](https://github.com/juancavallotti/octo/commit/15c53441d36667c4ed38e21175a41f20303955c5))


### Bug Fixes

* **desktop:** cancel runs, and bound output that is already streamed ([24ef4bc](https://github.com/juancavallotti/octo/commit/24ef4bc01eacdd7bdc59e9bbf70e78cbceb5c329))
* **desktop:** keep linked-to secrets and link cycles out of the build context ([3a0961f](https://github.com/juancavallotti/octo/commit/3a0961f656502a34d513bb98297253be36cc974b))
* **desktop:** keep the editor's octo first on the terminal's PATH ([748ffa1](https://github.com/juancavallotti/octo/commit/748ffa1c5ed1f2d56f0bed5a4ee8b73ce33209c2))
* **desktop:** keep zsh history the user's, and the shim on PATH once ([e25a33a](https://github.com/juancavallotti/octo/commit/e25a33a893723f96a7aebe2be3bb89ff51fd8431))
* **editor:** clear the terminal list with the shells it lists ([ffb8e99](https://github.com/juancavallotti/octo/commit/ffb8e99da7a31cb876c7dfa80afca9b1ab3b2d2d))
* **editor:** keep the terminal when the runner cannot run ([c337cb0](https://github.com/juancavallotti/octo/commit/c337cb013cdc138c9c33bfb94ed19b3c591ed868))
* **editor:** leave an IME composition's Escape to the input method ([102fe56](https://github.com/juancavallotti/octo/commit/102fe56bda91f5f39c90f2b7cbbc3da1bcb2d198))
* **editor:** let Option type characters in the terminal ([a6c2fd7](https://github.com/juancavallotti/octo/commit/a6c2fd756326ea3f3e85687934bd322d36859b43))
* **editor:** say a terminal failed to start without covering a live one ([6beb6b7](https://github.com/juancavallotti/octo/commit/6beb6b73ff756a45b75e0c21a010c0b6a89ea15c))
* **editor:** settle an in-place rename however its field is left ([042a025](https://github.com/juancavallotti/octo/commit/042a02530a13059539a0226a11540e513fe12061))


### Performance

* **editor:** load the Terminal tab when it is first shown ([9621c46](https://github.com/juancavallotti/octo/commit/9621c46d9cff5e70c05b5b0041f3d736d8a81c9d))


### Documentation

* **desktop:** package, run and push the folder as a container ([ecb437b](https://github.com/juancavallotti/octo/commit/ecb437b093906eafcfed70ce494a1b193a50adae))
* document the desktop terminal ([be882be](https://github.com/juancavallotti/octo/commit/be882be5321208c93053f1b48cc8d63d040ea2be))

## [0.11.9](https://github.com/juancavallotti/octo/compare/v0.11.8...v0.11.9) (2026-10-18)


### Features

* **desktop:** File → New → Flow, Config File, Resource, Test Suite ([f313c10](https://github.com/juancavallotti/octo/commit/f313c100b3e1778497c3ee619e8718ba722c9c1b))
* **desktop:** File, Edit, View and Run menus that drive the editor ([53bbf88](https://github.com/juancavallotti/octo/commit/53bbf88ae61938d679bc35228a328bbcb8f98ef9))
* **editor:** commands a host's menu can drive, with their status ([5f5c57c](https://github.com/juancavallotti/octo/commit/5f5c57c32ba6b22879a98a332785986648b81711))
* **editor:** fit the header and the document bar to narrower windows ([280444b](https://github.com/juancavallotti/octo/commit/280444b803e8ceeaec154b1cec38c11079720b15))
* **editor:** hold every file of a project and edit one at a time ([268ed02](https://github.com/juancavallotti/octo/commit/268ed02d62e57fb100eda67d13af4ff07a61fce3))
* **editor:** let a host start a new flow, file, resource or suite ([07eb3ed](https://github.com/juancavallotti/octo/commit/07eb3ed54bfe63cbfb605fe094cb3cce7a0f84b6))
* **editor:** model a project of config files ([46781ca](https://github.com/juancavallotti/octo/commit/46781caa37eb0e1a8d24fd118936bc50d9da4e4e))
* **editor:** name the commands a host may send ([25d0c76](https://github.com/juancavallotti/octo/commit/25d0c76abb4334116be7c42ee7fb31baf5cc4966))
* **editor:** remove any file from the file menu, with a trash can ([541e098](https://github.com/juancavallotti/octo/commit/541e09831646a6c2df23c0ed01547e1e983b6771))
* **editor:** resolve names across the project ([235a9b7](https://github.com/juancavallotti/octo/commit/235a9b742884cdbc1c1f221e4a30db81793975e9))
* **editor:** show canvas or YAML beside the file name ([82e0fb9](https://github.com/juancavallotti/octo/commit/82e0fb9f4d07588eeaad05668e9ef111f9c81d9e))
* **editor:** show the document bar's launchers as icons ([6cc7a74](https://github.com/juancavallotti/octo/commit/6cc7a749788b885f3405995093c15ebdf99f87ff))
* **editor:** show what octo validate finds ([b8a848b](https://github.com/juancavallotti/octo/commit/b8a848bb8ebd2b4011cd608204431096ce9da42a))
* **editor:** switch, add, rename and remove a project's files ([b7d049a](https://github.com/juancavallotti/octo/commit/b7d049ab68897ad4d7c56b99d604f46d71b2a830))
* **mcp:** integrations of several config files ([4172c24](https://github.com/juancavallotti/octo/commit/4172c248374d8439ba2a87af42deb639ad5f6321))
* **octo:** add octo validate ([f13e419](https://github.com/juancavallotti/octo/commit/f13e4196691f098899f0fc1f0cd4ac780ee4a681))
* **orchestrator:** address an integration's config files one at a time ([8fc7ad7](https://github.com/juancavallotti/octo/commit/8fc7ad7483d6df0b607fec7b8175ba14639311c4))
* **orchestrator:** multi-file bundles ([0e393ea](https://github.com/juancavallotti/octo/commit/0e393ea9f7e36de253edae03bf6c061bf5b82163))
* **orchestrator:** replace an integration's config files as a set ([e656787](https://github.com/juancavallotti/octo/commit/e65678725154d4425ea10317940dad347db2a9f9))
* **platform:** edit an integration's config files ([0aaeb9b](https://github.com/juancavallotti/octo/commit/0aaeb9bc4d0abd9327977e952ab5b38f9015f2fa))
* **run-host:** validate a project ([6b7c58e](https://github.com/juancavallotti/octo/commit/6b7c58e7a5cc2bdf78a486c14b15ddc20ec61c27))
* **runtime:** check a config's references statically ([72292a8](https://github.com/juancavallotti/octo/commit/72292a8947e988160f7ff9f97e80f6840f1177a3))
* **runtime:** load a config without its secrets ([879089e](https://github.com/juancavallotti/octo/commit/879089e0acb4c4e243b7a9cfd9807270979c45b0))
* **runtime:** name both files behind a merge collision ([eca1725](https://github.com/juancavallotti/octo/commit/eca1725b377999f091185c50d0e7d277e1ae9aab))
* **samples:** an integration split across files ([71acfc5](https://github.com/juancavallotti/octo/commit/71acfc59069f2aa5166a174e2314c4e7aa2603b0))
* **standalone:** the folder is the project ([213ca4e](https://github.com/juancavallotti/octo/commit/213ca4ee52652c0ceb7c67ba805c73c9dd3e8ab7))


### Bug Fixes

* **desktop:** keep the menu in step with the page's lifecycle ([7545cae](https://github.com/juancavallotti/octo/commit/7545cae16042d81a774b16799decf71d7d33347b))
* **editor:** cap a run error's width in the header ([2922391](https://github.com/juancavallotti/octo/commit/292239187538db535ef1dfc5b86a3768696f2fc5))
* **editor:** give emoji two cells in log output ([5e72712](https://github.com/juancavallotti/octo/commit/5e727129a54eeb62f1a375a67100d508a7e9682b))
* **editor:** give emoji two cells in log output ([572af59](https://github.com/juancavallotti/octo/commit/572af59dfe0d224a373cd585317262109bd111b1))
* **editor:** keep Run beside Save in the header ([1316180](https://github.com/juancavallotti/octo/commit/1316180350890763d4bee867a14e8ad04cba16a7))
* **editor:** name new flows apart from every file in the project ([dc1db7d](https://github.com/juancavallotti/octo/commit/dc1db7d5c383b59bd024ce0879d63d232135e457))
* **editor:** read and edit resource declarations across the project ([0eed26f](https://github.com/juancavallotti/octo/commit/0eed26faa1ec4a3aa11618432fcbd471e14a4972))
* **editor:** save a file nobody touched as it was loaded ([af454cf](https://github.com/juancavallotti/octo/commit/af454cfd96b95ad84ead95d0906a805863487f63))
* **editor:** test every flow in the project, not just the open file's ([a15a1a9](https://github.com/juancavallotti/octo/commit/a15a1a99f0f95a73592c330bbf482d1f1ff94af8))
* give MCP validation a well-formed run namespace ([4a10542](https://github.com/juancavallotti/octo/commit/4a10542deaddc64e0e3e45f3e7a84f3227bf91d8))
* **mcp:** check file names before validating a draft ([4325cea](https://github.com/juancavallotti/octo/commit/4325ceaa867ee716734d2c36a41a46ccc016c70c))
* **orchestrator:** check a file write merges inside its transaction ([75ce312](https://github.com/juancavallotti/octo/commit/75ce312a54e563ac379d7f10d077b051dcdb968c))
* **orchestrator:** refuse a bundle manifest that lists no config file ([455a7f0](https://github.com/juancavallotti/octo/commit/455a7f0a60e0f82b723a8a36e5dbd6546db1477b))
* **orchestrator:** say a config-file conflict once ([199f0ad](https://github.com/juancavallotti/octo/commit/199f0ad898a28a9a3df05c6cff7b358d13bf780f))
* **platform:** duplicate an integration with its resources and suites ([24b72fa](https://github.com/juancavallotti/octo/commit/24b72fa3bfce365bfa73f827ec0aba9f821474e5))
* **platform:** duplicate an integration with its resources and suites ([4c417ec](https://github.com/juancavallotti/octo/commit/4c417ecf955aef2616896bdd877ddbab7b4dccee))
* **platform:** leave no empty integration behind a refused create ([a797ab0](https://github.com/juancavallotti/octo/commit/a797ab0861ef404b2b8a16ba5287cf8257a30cd9))
* **platform:** say so when a failed copy cannot be cleaned up ([13e5b82](https://github.com/juancavallotti/octo/commit/13e5b82dddd69db25d340729c83406d5e4d0cb94))
* read octo validate's whole envelope; narrow a helper's comment ([1bc48d6](https://github.com/juancavallotti/octo/commit/1bc48d6532435fc14b729d416f73a5844a0f9142))
* **run-host:** refuse a malformed namespace in validate ([6eb48bf](https://github.com/juancavallotti/octo/commit/6eb48bf0042163d93ff1110f3ac88e0ad59bb180))
* **runtime:** accept a template the resource root holds ([84e4f83](https://github.com/juancavallotti/octo/commit/84e4f832b4833b2465504093487b295d80d4a016))
* **sidecars:** stage resources the runtime would not load as config ([9c72173](https://github.com/juancavallotti/octo/commit/9c721730e479ed64e05ff405411d1171e841832f))
* **standalone:** refuse to save a project that was not loaded ([45e9b4d](https://github.com/juancavallotti/octo/commit/45e9b4d9e73f4aef287f00184ecea0d7fd441605))


### Refactoring

* **editor:** the host contract is a project ([5de1d84](https://github.com/juancavallotti/octo/commit/5de1d843ca0a1916e648e9e2281e32ff94734298))
* **orchestrator:** drop single-definition writes ([a913416](https://github.com/juancavallotti/octo/commit/a9134161e074c27e8bdc3451b1e8875278963b33))


### Documentation

* octo validate and cross-file config rules ([4cf9b9e](https://github.com/juancavallotti/octo/commit/4cf9b9e5ef39765e4d49ef12bd24db01628e8e79))
* **runtime:** a performance tuning page ([22df878](https://github.com/juancavallotti/octo/commit/22df87889db1df809efc6bae55c1984f239b5e78))
* **runtime:** a performance tuning page ([13efd2a](https://github.com/juancavallotti/octo/commit/13efd2ade69b250dcc75f4dda7bc5968ed5838d9)), closes [#196](https://github.com/juancavallotti/octo/issues/196)
* **runtime:** size pool and listeners with workers ([26774fb](https://github.com/juancavallotti/octo/commit/26774fb36f5fee3ee54439d6e8f3518f7e421a81))
* splitting an integration across files ([500ab9c](https://github.com/juancavallotti/octo/commit/500ab9cf2b9c19abcfadc965e700c6a4037b4d4a))

## [0.11.8](https://github.com/juancavallotti/octo/compare/v0.11.7...v0.11.8) (2026-10-12)


### Bug Fixes

* **deps:** build with go1.27.2 via a toolchain directive in every module ([47b2539](https://github.com/juancavallotti/octo/commit/47b2539d6aa3538454b719f93351d225d2437488))
* **deps:** bump golang.org/x/net and golang.org/x/text for reachable CVEs ([498cf46](https://github.com/juancavallotti/octo/commit/498cf468f1c7379e1fc3fc691422395d5e813dc4))


### Documentation

* document dependency updates and the vulnerability scan ([7c662de](https://github.com/juancavallotti/octo/commit/7c662de70caa372d6dde1723437d183d82966bf6))

## [0.11.7](https://github.com/juancavallotti/octo/compare/v0.11.6...v0.11.7) (2026-09-27)


### Features

* **agent:** let somebody show Dr. Octo what they are asking about ([e9ed09b](https://github.com/juancavallotti/octo/commit/e9ed09b2a1cdf713fb1ab32ee9d17f11865cc7e1)), closes [#507](https://github.com/juancavallotti/octo/issues/507)
* **ai-agent:** send attachments on the opening turn, shed them after it ([3319f91](https://github.com/juancavallotti/octo/commit/3319f91ae272e9fd82abba8beadd49a5e981b18e)), closes [#507](https://github.com/juancavallotti/octo/issues/507)
* **ai-mapping:** state the input turn, send attachments, receive media ([61e4e4b](https://github.com/juancavallotti/octo/commit/61e4e4bcdce13a19220f9ffa10cf20336513341b)), closes [#507](https://github.com/juancavallotti/octo/issues/507)
* **ai:** multimodal agents — attachments in, generated media out ([d17fe53](https://github.com/juancavallotti/octo/commit/d17fe53e1454e2f0a5325c69f0802c1395ad29f0))
* **ai:** read attachments out of CEL, and count them toward the budget ([7703c4e](https://github.com/juancavallotti/octo/commit/7703c4ede583856a21e17133158733ea094b9023)), closes [#507](https://github.com/juancavallotti/octo/issues/507)
* **ai:** run an agent's tool calls in parallel ([5f1a472](https://github.com/juancavallotti/octo/commit/5f1a4727b9c507f9c1d52026fffccdfa4052fb94))
* **ai:** run an agent's tool calls in parallel ([ade2326](https://github.com/juancavallotti/octo/commit/ade23267de0cbeb63e8ced828d087b759d1138ac))
* **core:** carry non-text content in the LLM contract ([d25dd41](https://github.com/juancavallotti/octo/commit/d25dd41df58f102ddd85672af8b1091296fde1ff)), closes [#507](https://github.com/juancavallotti/octo/issues/507)
* **desktop:** offer the restart a downloaded update is waiting for ([efd9b5a](https://github.com/juancavallotti/octo/commit/efd9b5a547eebc3d1e3fbe8f93b1064dbd9697b9))
* **llm-anthropic:** send images, PDFs and text files on a user turn ([b8fc2dc](https://github.com/juancavallotti/octo/commit/b8fc2dc12568cd078fb15d37c65c3ee800c3abd9)), closes [#507](https://github.com/juancavallotti/octo/issues/507)
* **llm-gemini:** send attachments, and carry generated media back ([8afd2bb](https://github.com/juancavallotti/octo/commit/8afd2bb0fbbb79b2d141f1dc7f48552360470be5)), closes [#507](https://github.com/juancavallotti/octo/issues/507)
* **llm-openai:** send attachments, and carry a generated image back ([aded4d8](https://github.com/juancavallotti/octo/commit/aded4d893d4854e7ddbd4a77b43bce0aaeb4305b)), closes [#507](https://github.com/juancavallotti/octo/issues/507)
* **llm-openrouter:** send attachments, and carry a generated image back ([e49db9a](https://github.com/juancavallotti/octo/commit/e49db9a7a07ba4f6d0ed069b5b4aedf571bdfd29)), closes [#507](https://github.com/juancavallotti/octo/issues/507)
* **orchestrator:** name the LLM the agent runs against on its status ([a3f899f](https://github.com/juancavallotti/octo/commit/a3f899fb62dd62ba0eaab01d97aa6f538493f013)), closes [#507](https://github.com/juancavallotti/octo/issues/507)
* **platform:** let Dr. Octo be shown a file, not told about one ([05d8587](https://github.com/juancavallotti/octo/commit/05d85874d99218d77cfe4097abc25b74fee795cc)), closes [#507](https://github.com/juancavallotti/octo/issues/507)


### Bug Fixes

* **ai:** match media families by prefix, and fix the sample's own command ([89dd0c7](https://github.com/juancavallotti/octo/commit/89dd0c7915083c11813a201e7f2bde7d504fd49d))
* **desktop:** actually install the update, and say one is waiting ([4fef9d6](https://github.com/juancavallotti/octo/commit/4fef9d69f4f502570575c88f9eba9ba35b357554))
* **desktop:** install the downloaded update instead of discarding it ([b03e27c](https://github.com/juancavallotti/octo/commit/b03e27cefb061205b46194c6895dbd29a3474ea9))
* **desktop:** let a pushed update status outrank the read that raced it ([f47dd37](https://github.com/juancavallotti/octo/commit/f47dd37f18083c6052b1e0f0ab3aa7b150239562))
* **dolphin:** quiet gosec's G703 on the $OCTO_PATH override ([eda9483](https://github.com/juancavallotti/octo/commit/eda9483ae869d806eae1b334f35deacb37e9068c))
* **platform:** never take a file the message cannot carry ([938367b](https://github.com/juancavallotti/octo/commit/938367b2dd2b2d426452eccfbf5ea19d9e10b67c))


### Documentation

* **ai:** a multimodal sample, and the guide section that explains it ([7ba290a](https://github.com/juancavallotti/octo/commit/7ba290a9339403ec3c5abb2537ca6c8373743851)), closes [#507](https://github.com/juancavallotti/octo/issues/507)
* **ai:** attachments, the one-turn rule, and what each provider accepts ([189471f](https://github.com/juancavallotti/octo/commit/189471f70cb0b78cf735308251c55199934ec407)), closes [#507](https://github.com/juancavallotti/octo/issues/507)
* **ai:** name what a per-call copy does not isolate ([c11868f](https://github.com/juancavallotti/octo/commit/c11868f27fa8fb0292afc0057658f8873fdf79a0))
* **ai:** say that a turn's tool calls run together ([2b57e4e](https://github.com/juancavallotti/octo/commit/2b57e4e9942064cf02c4aa3873497d611a9c8b51))

## [0.11.6](https://github.com/juancavallotti/octo/compare/v0.11.5...v0.11.6) (2026-09-14)


### Features

* **ai:** forward per-run context to the agent memory services ([ded22bc](https://github.com/juancavallotti/octo/commit/ded22bc4b5007a2653dca8f2fb4532f04b3857f3))
* **ai:** forward per-run context to the agent memory store ([ad3a72c](https://github.com/juancavallotti/octo/commit/ad3a72cb1eb619d6ae05187d4ccae8293675d542))
* **orchestrator:** read the context a flow forwards with its memory calls ([a9b3523](https://github.com/juancavallotti/octo/commit/a9b35237aa75247ae5a9a989fa368e702420eb3a)), closes [#504](https://github.com/juancavallotti/octo/issues/504)
* **services:** carry the forwarded agent context to a remote store ([46c934f](https://github.com/juancavallotti/octo/commit/46c934fdda7c90a1c8afef6de6b269de2ba76aa4))


### Bug Fixes

* refuse a null forwarded value, and keep it off another host ([1956a04](https://github.com/juancavallotti/octo/commit/1956a04aae79f5cc8143cdbe3054e629e00d5989))


### Refactoring

* **expr:** one evaluator for settings that take a whole map ([d846da0](https://github.com/juancavallotti/octo/commit/d846da06c693ae43de017d5bb7b17b659b0198f3))

## [0.11.5](https://github.com/juancavallotti/octo/compare/v0.11.4...v0.11.5) (2026-09-14)


### Features

* **connectors:** add the crypto connector and its encrypt/decrypt blocks ([d78d0b6](https://github.com/juancavallotti/octo/commit/d78d0b630194cd4def093a0fc0132a622ebd9224))
* **core:** add the cryptox encryption primitives ([9b938f5](https://github.com/juancavallotti/octo/commit/9b938f5eeb38aa408dbbf578a919cc63d438bef5))
* **core:** add the toAes/fromAes and toChacha/fromChacha expressions ([16ad0c6](https://github.com/juancavallotti/octo/commit/16ad0c62112b9be2edef7bcfcfc1287c6f56fc0e))
* encryption for flows — a crypto connector, encrypt/decrypt blocks, and cipher expressions ([b452473](https://github.com/juancavallotti/octo/commit/b452473fa6212493eeca54a502876191de3437dd))


### Bug Fixes

* **core:** reject RSA keys that cannot do the job, and stop overclaiming ([cc9164e](https://github.com/juancavallotti/octo/commit/cc9164ea1b5b13024bd579616dff035e681b57be))
* **platform:** classify the encrypt and decrypt blocks ([3b2f457](https://github.com/juancavallotti/octo/commit/3b2f4575ddcc60ecc1db2d4f39267493a9298d15))


### Documentation

* document the crypto connector and the cipher expressions ([f309930](https://github.com/juancavallotti/octo/commit/f3099302da3310d124e52de8c4571c0c0bd12864))
* the key must be random, and rsa-oaep needs one key not two ([3473a48](https://github.com/juancavallotti/octo/commit/3473a48d1670821b9edd4480dbf87e75d833bb2b))

## [0.11.4](https://github.com/juancavallotti/octo/compare/v0.11.3...v0.11.4) (2026-09-13)


### Bug Fixes

* **desktop:** attach the update manifest to the release ([523affd](https://github.com/juancavallotti/octo/commit/523affd599c8d1c5f64d3e72aad920b1aef7a070))
* **desktop:** attach the update manifest to the release ([9a382c7](https://github.com/juancavallotti/octo/commit/9a382c77021cff4c9a4fe61de694f31619755de9))
* **platform:** let the image optimizer write its cache ([cee8c11](https://github.com/juancavallotti/octo/commit/cee8c11d467e92a781c114f5d441b89eb553cadc))
* **platform:** let the image optimizer write its cache ([26e19e9](https://github.com/juancavallotti/octo/commit/26e19e912454d06233a07fd76a3a696109ed71a0))
* **platform:** read the session cookie under the name https gave it ([9aa3ab5](https://github.com/juancavallotti/octo/commit/9aa3ab52f26391cd22d1f6ec462d792688354150))
* **platform:** read the session cookie under the name https gave it ([306d65c](https://github.com/juancavallotti/octo/commit/306d65c82c1378433bdf35ac615566a70155aa01))

## [0.11.3](https://github.com/juancavallotti/octo/compare/v0.11.2...v0.11.3) (2026-09-13)


### Features

* a deployment is lent as much of the platform as it was deployed to reach ([f17079c](https://github.com/juancavallotti/octo/commit/f17079c0e26e04de9166666f4ed0285d495a8b70))
* a deployment is lent as much of the platform as it was deployed to reach ([6a7108d](https://github.com/juancavallotti/octo/commit/6a7108ddd29798bde422a97f5bdb9738d131e50f))
* a deployment's own identity, and one place that decides what a run acts as ([cf9a2ea](https://github.com/juancavallotti/octo/commit/cf9a2ea62ede091548ee93232c8d4395cf73e736))
* **agent:** Dr. Octo spends the token of whoever is chatting ([84eff98](https://github.com/juancavallotti/octo/commit/84eff98c1298a4c7f87e0fd85a515297a72e86bd))
* **agent:** spend the caller's token on the observability API ([541fbee](https://github.com/juancavallotti/octo/commit/541fbeec2ad347a45eb0083872851cb7e396d1f8))
* **desktop:** a Settings window for the runtime and updates ([c32066e](https://github.com/juancavallotti/octo/commit/c32066e808ffacbc3c1c1005f311dd69e14c8e1c))
* Dr. Octo is installed able to do the job he is installed for ([af6bb89](https://github.com/juancavallotti/octo/commit/af6bb8930c5231831f83549aaa3152b3a47bc749))
* **editor:** a callout component, and save failures go to the problems tab ([759e3c7](https://github.com/juancavallotti/octo/commit/759e3c727b06a4e1775c0925fc447023e373744a))
* **editor:** add components from a Cmd+/ palette ([958aa4e](https://github.com/juancavallotti/octo/commit/958aa4ef2321a3ce70c5888a2ae67741b3fca854))
* **editor:** CEL completion that knows where the caret is ([effa89c](https://github.com/juancavallotti/octo/commit/effa89cbdc574d737abf7618bc7347d92c176417))
* **editor:** Cmd+Enter runs, Cmd+. stops ([60be200](https://github.com/juancavallotti/octo/commit/60be200939fd973c9c1d4421c5876bbcb7f25aaa))
* **editor:** complete the body a source says it will send ([d4dcb34](https://github.com/juancavallotti/octo/commit/d4dcb34246d22bc3e781bb559efac93d3ee97043))
* **editor:** learn message shapes from every flow run ([a6ede21](https://github.com/juancavallotti/octo/commit/a6ede2163b1a3326ce6a96a2a868aba9847ee140))
* **editor:** learn message shapes from the tests you run ([1f307af](https://github.com/juancavallotti/octo/commit/1f307afb5ed1849e30f191ead2ce952648c607ce))
* **editor:** read CEL scope from mocks, inputs and test suites ([3d67877](https://github.com/juancavallotti/octo/commit/3d67877dbe6b6b7d163edb61f4281a41b0a0eb34))
* **editor:** read the body a flow states outright ([7602b03](https://github.com/juancavallotti/octo/commit/7602b0311cf840582f4e785dea16305eb95c6b7a))
* **editor:** run pure flows unasked to learn their message shapes ([c7b70cf](https://github.com/juancavallotti/octo/commit/c7b70cf633bd747b36d0f5fc55b193f375633c4e))
* **editor:** run pure flows unasked to learn their message shapes ([a3e8bd4](https://github.com/juancavallotti/octo/commit/a3e8bd418dde3562345dee0b1ee96db32ea3d9ef))
* **editor:** undo and redo on the document bar ([65addf4](https://github.com/juancavallotti/octo/commit/65addf46561e00ec614f8203867318eb42638f32))
* **editor:** undo, redo, and keyboard selection commands ([c2265d0](https://github.com/juancavallotti/octo/commit/c2265d01fb6d9feeee3712d66eaa3b1c76c7105d))
* **helm:** deploy the iam service ([e1dbf6b](https://github.com/juancavallotti/octo/commit/e1dbf6b48a3eb6a10b9fb0960ea00fce142cb42d))
* **helm:** give the platform iam's address and iam the accepted audiences ([52281ca](https://github.com/juancavallotti/octo/commit/52281caccdf9d4d72c4be0c05ecc2a3ad16227b9))
* **helm:** single sign-on is not optional ([ef875a3](https://github.com/juancavallotti/octo/commit/ef875a38c39184abcf45d2566441671b7a4aad04))
* **http:** let a request carry headers and report its status ([d50cc2d](https://github.com/juancavallotti/octo/commit/d50cc2d73e45184caafe6a12aab26a4c6948fffc))
* **iam:** a machine token renews however long ago it expired ([3200b33](https://github.com/juancavallotti/octo/commit/3200b33e87b5eedf889bd51e173be33b75556ca2))
* **iam:** a self-rotating signing keyset published as JWKS ([c5d3693](https://github.com/juancavallotti/octo/commit/c5d3693d80d517de97ac79e225dc85688dbab53a))
* **iam:** accept a set of audiences and read the email from userinfo ([101e4df](https://github.com/juancavallotti/octo/commit/101e4df3ec5915460320620e8ed4aaf805ae0b9f))
* **iam:** admit only provisioned users after the first ([3dde916](https://github.com/juancavallotti/octo/commit/3dde916e80cbd3baa3316f52c8e7a401e162764c))
* **iam:** authenticate the user-management routes ([9f6c4b8](https://github.com/juancavallotti/octo/commit/9f6c4b8fc66684321d49c65c562ce4b3a8e76d86))
* **iam:** create, update and delete users ([0f8db98](https://github.com/juancavallotti/octo/commit/0f8db98c4813e97b143ce1710fe4d143a9282813))
* **iam:** encrypt stored signing keys with the platform's existing key ([6994002](https://github.com/juancavallotti/octo/commit/699400245e2dbe37017642c63740c227ade2fa84))
* **iam:** exchange an OIDC token for a platform JWT ([e1f751f](https://github.com/juancavallotti/octo/commit/e1f751f3a69bc3f6a5425f191981a91c6420e0e7))
* **iam:** introduce the identity service module ([cdc02cc](https://github.com/juancavallotti/octo/commit/cdc02cc35bff27bbcaf77ef64c5707cd018a2f46))
* **iam:** mint machine tokens on behalf of a user ([e2a376a](https://github.com/juancavallotti/octo/commit/e2a376a09e4e9b3b2b9db31b4fc5dccb64098672))
* **iam:** own platform users and the roles granted to them ([ac3700e](https://github.com/juancavallotti/octo/commit/ac3700ebb938af721efddab2b46f423b22e725f5))
* **iam:** provision people by address, and discover the subject ([2ae97f8](https://github.com/juancavallotti/octo/commit/2ae97f83b90ac5269f2c56a8f281ec3ac92b5e98))
* **iam:** refresh an expiring platform token within a grace window ([4406a6a](https://github.com/juancavallotti/octo/commit/4406a6ab1b29bdca961a59b94a9968a8e54b11bc))
* **iam:** scaffold the identity service module ([0ed0620](https://github.com/juancavallotti/octo/commit/0ed062098395af5a013af61d4b00149828f64455))
* **iam:** serve the user bootstrap the orchestrator used to ([db07e2c](https://github.com/juancavallotti/octo/commit/db07e2cedcc267c1f7035cbd22d63d51d3b14df9))
* **mcp:** exchange the OAuth access token for a platform token ([8c30685](https://github.com/juancavallotti/octo/commit/8c3068588ef92659c03c880eeb679b0bae79da3e))
* **observability:** authorize every request ([cdf3acc](https://github.com/juancavallotti/octo/commit/cdf3accf7bc459e4cbff4d384e33dcd6c9ae11fa))
* **orchestrator:** a pod it starts holds no capability it was never given ([a6b1428](https://github.com/juancavallotti/octo/commit/a6b1428df5978563636c4ddab14873e2f698e804))
* **orchestrator:** a pod reads its own integration's frozen resources only ([bc32f22](https://github.com/juancavallotti/octo/commit/bc32f2297fe2cfcd7e982eb47fb7aad10f83959f))
* **orchestrator:** ask iam for a deployment's identity ([abd11ff](https://github.com/juancavallotti/octo/commit/abd11fff11d65c4565c09a2289aa23fcbb4b3074))
* **orchestrator:** authorize every request ([85310ec](https://github.com/juancavallotti/octo/commit/85310ec4e22c7b0f3f0f82aaf18f75ed359b9b98))
* **orchestrator:** carry the caller's credential on the request context ([046ed6e](https://github.com/juancavallotti/octo/commit/046ed6e2ce117e45321c4bbdd32983922b73a041))
* **orchestrator:** mount each deployment a token of its own ([115b419](https://github.com/juancavallotti/octo/commit/115b4191429b6a22613b9a8330730e703d6f50da))
* **platform:** a deployment says on its card what it may do and what it is ([93805c5](https://github.com/juancavallotti/octo/commit/93805c567bb330f95fca4a926b4dad34c408d427))
* **platform:** add a person from a dialog, and page the directory ([045781c](https://github.com/juancavallotti/octo/commit/045781c1fd395bd5ac7152e4bc6f6eb61887a685))
* **platform:** default the write roles to everything but monitor ([2c5b596](https://github.com/juancavallotti/octo/commit/2c5b59624df5d51fdbbec663189b3c8a9dbfff1e))
* **platform:** each grant wears its own colour and mark ([508ac2c](https://github.com/juancavallotti/octo/commit/508ac2c4c6d5c219ef15871a28129b89b921f89f))
* **platform:** exchange the sign-in token for a platform token ([1d79006](https://github.com/juancavallotti/octo/commit/1d790061166612ab0d3f81b943cafb464861d180))
* **platform:** expose the caller's roles to client components ([a6c78e0](https://github.com/juancavallotti/octo/commit/a6c78e0948bd9070c28b4910a80767d5822a56f3))
* **platform:** gate the admin section on platform:admin ([5751f4c](https://github.com/juancavallotti/octo/commit/5751f4c520df527555fca5ec9c75546acc0d25b3))
* **platform:** manage users and their roles from the admin section ([2aa1be7](https://github.com/juancavallotti/octo/commit/2aa1be72ef11b06ce1bfdce8eb62c5af65e6049e))
* **platform:** reflect what the caller may do in what the screens offer ([a0d6f8c](https://github.com/juancavallotti/octo/commit/a0d6f8c201feb868867e444b8b3541e349729b46))
* **platform:** require single sign-on ([6650d1e](https://github.com/juancavallotti/octo/commit/6650d1e3f5e8312e998531beb1536cb6b700d74a))
* **platform:** send the caller's platform token to the orchestrator ([d69b77b](https://github.com/juancavallotti/octo/commit/d69b77bab8e9ca2c91bc157b9f8422865606c61b))
* roles are granted in a dialog, and the table says who the provider thinks you are ([98cd1e4](https://github.com/juancavallotti/octo/commit/98cd1e4b14eebd204c562f6ae3a3829059bafb91))
* **runtime:** read the orchestrator token from a file and renew it ([ecba21b](https://github.com/juancavallotti/octo/commit/ecba21b8816c34d8789860df97458b7c25ebb36d))
* **runtime:** renew the orchestrator token at start ([f685aeb](https://github.com/juancavallotti/octo/commit/f685aeb51df415495f9ccc1f1470af29e40fd2f0))
* **runtime:** trace a one-shot invoke, and a whole test suite ([4d37a8f](https://github.com/juancavallotti/octo/commit/4d37a8f1f9b35f0d44f33f2d2ec2c9c0faa5da45))
* **sql:** grant admin to every user that predates the role table ([e29540e](https://github.com/juancavallotti/octo/commit/e29540e78e6bbe02aa485926aac3b7aeee3fbc0a))


### Bug Fixes

* **desktop:** resolve the folder to restart on inside the queue ([42c4885](https://github.com/juancavallotti/octo/commit/42c48850d067ac5478deffbae60908e10e14bc7f))
* **desktop:** run the editor server on the dock-less helper ([b347e76](https://github.com/juancavallotti/octo/commit/b347e762accc152d7343fcfc8348cc554a3d69a9))
* **editor:** a withheld key stays withheld ([af4eef6](https://github.com/juancavallotti/octo/commit/af4eef63c668a170049dbb51794f1b7e666e26cd))
* **editor:** Cmd+/ inserts after the selected component ([ca021bf](https://github.com/juancavallotti/octo/commit/ca021bf5cdc5d74c88bae62d5b2d83af11a1b81a))
* **editor:** Cmd+Enter runs with the caret still in a field ([43619cf](https://github.com/juancavallotti/octo/commit/43619cf7d40b46c3ff8a4c12c2974015a246a922))
* **editor:** complete nested receivers, and say where a shape came from ([77b7789](https://github.com/juancavallotti/octo/commit/77b77894f7d076534aa50946df30a76d4135388c))
* **editor:** re-learn when the input changed, and when a run raced an edit ([b220ea2](https://github.com/juancavallotti/octo/commit/b220ea2ccb58cc31492fced46e68dd6cceb33c68))
* **editor:** the palette ranks by the id you typed, and holds focus ([62d3339](https://github.com/juancavallotti/octo/commit/62d3339d47f142e435526defd34bda029447e641))
* **helm:** one place names the callback origin, and the welcome page says IAM_URL ([5558ca0](https://github.com/juancavallotti/octo/commit/5558ca0c5171655c95d21d49aa5aae88ba8c1dc7))
* **iam:** a deployment's token carries no profile of the person who lent it ([7568bc3](https://github.com/juancavallotti/octo/commit/7568bc3260dd3117cc866bf2de79f3886c2809ce))
* **iam:** a grant refused for the caller's sake does not blame the target ([5fad8d5](https://github.com/juancavallotti/octo/commit/5fad8d55ebce10ced643f6ece59d7b4f0255e584))
* **iam:** a refresh that could not be answered is not a refusal ([5c084a3](https://github.com/juancavallotti/octo/commit/5c084a3f27716b9b7020b9f42ef2b82e2b59a7c1))
* **iam:** carry the refresh failure taxonomy through this branch ([00b71f6](https://github.com/juancavallotti/octo/commit/00b71f60db5d0a8f1b08e980b9448dea496365ed))
* **iam:** decide about the last administrator atomically ([c2734a3](https://github.com/juancavallotti/octo/commit/c2734a3cc7809cc6489a6b75905827ecf6341deb))
* **iam:** only somebody who may deploy can lend a deployment an identity ([6e96891](https://github.com/juancavallotti/octo/commit/6e96891da782c8028764e0d0250b9559380ba285))
* **iam:** six from review — timeouts, discovery under lock, issuer, CI ([d5591bc](https://github.com/juancavallotti/octo/commit/d5591bc174e33f1f02659c0d9b690cfe8a907639))
* **iam:** the refresh grace never worked against a real clock ([88df310](https://github.com/juancavallotti/octo/commit/88df310dee6f121374d0e7669e0e933764db9998))
* **observability:** bound the keyset refresh, check nbf, and mean the env rule ([01f9029](https://github.com/juancavallotti/octo/commit/01f902901adac84643edf0a5e200d8a6a8db16fc))
* **orchestrator:** a deployment gets an identity or the deploy fails ([e882527](https://github.com/juancavallotti/octo/commit/e88252751b651b16cad496e0bc235e2d99f92d42))
* **orchestrator:** a deployment's token opens its own deployment and no other ([d3ffebf](https://github.com/juancavallotti/octo/commit/d3ffebfd22e33cb2f57a5988538654a791fb29a9))
* **orchestrator:** bound the keyset fetch and detach it from the caller ([9a6a3b4](https://github.com/juancavallotti/octo/commit/9a6a3b4362785561c8e52d94cbe3d3b1ec03e2f9))
* **orchestrator:** bound the keyset refresh, and say what a pod actually reads ([47341e0](https://github.com/juancavallotti/octo/commit/47341e07bcbb3396feb06420ab76ca8a511e71d1))
* **orchestrator:** let the routes that authenticate themselves through ([21fa8b8](https://github.com/juancavallotti/octo/commit/21fa8b801ac26ce858e22ab069fca932b41046fe))
* **orchestrator:** name the uid, or the pod does not start at all ([8a02d3b](https://github.com/juancavallotti/octo/commit/8a02d3b735ac452bd4154e981f3a95c3e297546c))
* **orchestrator:** the mounted token has to be readable by the runtime ([71f6e15](https://github.com/juancavallotti/octo/commit/71f6e15ffb922bc805e107044180b9ecdd3b5523))
* **platform:** send the caller's token when reading the agent's status ([77049be](https://github.com/juancavallotti/octo/commit/77049be82f58342009124d1ae37130fbc2d9fe11))
* **platform:** the advanced deploy warnings read as callouts, not as alarms ([54f8766](https://github.com/juancavallotti/octo/commit/54f87668a3c6a7fd3c1fdb27a0ec7425e9a909e7))
* **platform:** the deployment card's pills wrap instead of leaving the card ([58ef2e8](https://github.com/juancavallotti/octo/commit/58ef2e86dab337b43d909198211ba85b04ccb505))
* **platform:** the refusal titles name every role that would have done ([074e50d](https://github.com/juancavallotti/octo/commit/074e50da886b93e36959ae06552e8aa0b8192794))
* **runtime:** the token stays readable while it is being renewed ([92bc76b](https://github.com/juancavallotti/octo/commit/92bc76b9aa74182dfbbd0c2e387946dfb1d22f2a))
* **sql:** the iam signing key private half is encrypted ([9dd7048](https://github.com/juancavallotti/octo/commit/9dd7048536c0a538f3007aa7f78b1a28e4886713))
* **standalone:** notice flow files changed outside the editor ([fe45007](https://github.com/juancavallotti/octo/commit/fe4500753e2ad50950c3a974dca9f86e18ec1c5a))
* **standalone:** the watcher notices .yml flows too ([d5352d9](https://github.com/juancavallotti/octo/commit/d5352d9c79badc0f25c5dca5566a6b074e9bd6fc))


### Refactoring

* **iam:** a signing key verifies what it signed for good ([b3371f9](https://github.com/juancavallotti/octo/commit/b3371f9f7ec71907300738204a6ad8d1d8171131))
* **iam:** drop the refresh grace window ([599f5cf](https://github.com/juancavallotti/octo/commit/599f5cfe351102830df6dd933d2a2f1aec9e59d1))
* **iam:** drop the unauthenticated user bootstrap ([a963782](https://github.com/juancavallotti/octo/commit/a96378244063a2185693d76ab919d083789b3c1d))
* **iam:** slice by feature, not by layer ([b9aaab3](https://github.com/juancavallotti/octo/commit/b9aaab3a9a469348f20d75b46d41fde73775faee))
* **mcp:** drop the API-key branch from the token verifier ([72d1b51](https://github.com/juancavallotti/octo/commit/72d1b51ad2fc86e567830c067ce9e2375d568ad2))
* **orchestrator:** remove the user module ([2f13aa8](https://github.com/juancavallotti/octo/commit/2f13aa85b7048127bfc0cd85a8623480cf52e12c))
* **platform:** one way to reach the observability service ([fc49ea0](https://github.com/juancavallotti/octo/commit/fc49ea09cd14b961616a9b793dd23c31355e5ab9))
* **platform:** one way to reach the orchestrator ([d0b7626](https://github.com/juancavallotti/octo/commit/d0b7626d208aa75d339f18e2c011f7242320d1ec))
* **platform:** point the identity calls at iam ([46e24b9](https://github.com/juancavallotti/octo/commit/46e24b91b1990207f1841c8bc55b792fba96c244))
* **terraform:** single sign-on is not optional ([3005bc8](https://github.com/juancavallotti/octo/commit/3005bc83f27c8dce956d8151e9bc793e6575a12e))


### Documentation

* api keys do not reach the mcp endpoint ([9c13417](https://github.com/juancavallotti/octo/commit/9c13417e1e4494890cde4363361529225151adc2))
* **blocks:** a block documents what it does, not what surrounds it ([b61d83b](https://github.com/juancavallotti/octo/commit/b61d83bc0990e1f0630e639fcf78099d216903dd))
* **blocks:** a block documents what it does, not what surrounds it ([7f64291](https://github.com/juancavallotti/octo/commit/7f642917124ae542e234059de6c0c75620369e0b))
* comments document their own layer, and nothing else ([dfe4611](https://github.com/juancavallotti/octo/commit/dfe46114a6684219eaaec2c2cc7d5859369efabc))
* comments document their own layer, and nothing else ([0a48521](https://github.com/juancavallotti/octo/commit/0a48521ef73d45d7bc1dcc99e76507d9439ddd9a))
* **connectors:** a connector explains itself, not its neighbours ([bfd236a](https://github.com/juancavallotti/octo/commit/bfd236a6d71bd3228a763838f38c37d3fcec35d7))
* **connectors:** a connector explains itself, not its neighbours ([eb1e4fa](https://github.com/juancavallotti/octo/commit/eb1e4fa40de9c38e22e548895a9232b0a68416a4))
* **core:** comments that document core, and not what sits above it ([39c5d14](https://github.com/juancavallotti/octo/commit/39c5d146b588814e8f790f3337d8aa65635cb466))
* **core:** comments that document core, and not what sits above it ([48eef80](https://github.com/juancavallotti/octo/commit/48eef8004fb46dee0038df931ae054c63f79953f))
* **desktop, standalone, packages:** the lower layers stop naming the apps above them ([1919830](https://github.com/juancavallotti/octo/commit/19198304aa8f87f28929a7aa44d2db0327dc0b15))
* **desktop:** comments document the shell, not its packaging history ([f5828cd](https://github.com/juancavallotti/octo/commit/f5828cdbd1eb53405583aed495c3429734dfaace))
* **desktop:** point people at the desktop downloads ([0b9b85e](https://github.com/juancavallotti/octo/commit/0b9b85eed6c163bed236174fe1fcb08514fbed73))
* **desktop:** point people at the desktop downloads ([ecd2445](https://github.com/juancavallotti/octo/commit/ecd2445f8ea84686d55a777d285a98814b8d5006))
* **editor:** comments document the editor, not the apps around it ([601315c](https://github.com/juancavallotti/octo/commit/601315c147e2b9b75b6edbadcf19c7a052f922a6))
* **editor:** document the editor's keyboard shortcuts ([e20e512](https://github.com/juancavallotti/octo/commit/e20e512eb403d04d6dcdcd46294080c5e3ed749c))
* **editor:** the editor stops explaining itself by its hosts ([60bb60f](https://github.com/juancavallotti/octo/commit/60bb60f8d8bc88eab113e8aff184837f24ced6f0))
* **editor:** zoom to fit is !, with the Shift already in it ([2e8b509](https://github.com/juancavallotti/octo/commit/2e8b50923395d726cc6c87b33e9d18536ccdbb1c))
* **iam, sidecars:** stop explaining these modules by what sits around them ([12b6ee2](https://github.com/juancavallotti/octo/commit/12b6ee2479b9833de49da40cfd6fd41007340775))
* **iam:** comments that document iam and not its callers ([87d18c0](https://github.com/juancavallotti/octo/commit/87d18c0ec8ce3c9062e48bf49a3796dcaf4f2837))
* **iam:** document the module, the service and its configuration ([4fa72b0](https://github.com/juancavallotti/octo/commit/4fa72b07e2155f163a4bca602f70d21c7e747e50))
* name the two settings a runtime pod's credential uses ([7056f50](https://github.com/juancavallotti/octo/commit/7056f50c31fb39ae702cb3324e5d2e168303cc93))
* **observability:** comments document their own layer, and nothing else ([0c956f5](https://github.com/juancavallotti/octo/commit/0c956f5cb61024bccf96009f02203e5c33c22533))
* **observability:** comments that document the service, not its rename ([b906f74](https://github.com/juancavallotti/octo/commit/b906f74ecdbda08884e232aad3d1bcb5b098a838))
* **observability:** regenerate the API description from the trimmed comments ([306cfe3](https://github.com/juancavallotti/octo/commit/306cfe31ad63dd8a2692322b229273940a0bb467))
* **orchestrator:** comments document their own layer, and nothing else ([dd77da0](https://github.com/juancavallotti/octo/commit/dd77da0c41ab512a1d7e5f1f642d601330af5af8))
* **orchestrator:** comments that stop narrating incidents and siblings ([1d1f514](https://github.com/juancavallotti/octo/commit/1d1f5142b98609b9e6bea483428c5b80e8ef25f1))
* **orchestrator:** regenerate the API description from the trimmed comments ([881bce2](https://github.com/juancavallotti/octo/commit/881bce2f492dd51361276170f57cd5d6b161ed2d))
* **packages:** the lowest layer stops naming the apps above it ([45c2f50](https://github.com/juancavallotti/octo/commit/45c2f50f45f0a64d059b08723f0978aaf539d5d7))
* **platform:** comments document their own layer, and nothing else ([2477960](https://github.com/juancavallotti/octo/commit/2477960a325f31bd93f322ea7da753d5a00fa2c1))
* **platform:** comments that document their own unit ([ccd22a0](https://github.com/juancavallotti/octo/commit/ccd22a053d08c411be279ebc760766f4adaefb93))
* roles are rows in iam, not an id-token claim ([7e5b7ca](https://github.com/juancavallotti/octo/commit/7e5b7cac6a63665a00c3a8045d02a5fa0ebb163f))
* **runtime:** the remaining packages stop naming their consumers ([39d82dd](https://github.com/juancavallotti/octo/commit/39d82dd5726ecfb2a82ae344c459340206eab77d))
* **runtime:** the remaining packages stop naming their consumers ([7dec5a1](https://github.com/juancavallotti/octo/commit/7dec5a17588db52fa510223b1337534ebaeb75ba))
* **services:** each module documents itself, not its siblings or its caller ([d88d52f](https://github.com/juancavallotti/octo/commit/d88d52fe2cfb8b488871ef0e2d096d56628130a8))
* **services:** each module documents itself, not its siblings or its caller ([79bc515](https://github.com/juancavallotti/octo/commit/79bc51527105f3b96029e19cf638c8b274cbd864))
* **sidecars:** stop explaining a sidecar by what sits around it ([fcbe9ba](https://github.com/juancavallotti/octo/commit/fcbe9ba53d599339cd0032db8dd18da7acfd662a))
* signing in is the only way into the platform ([3102a15](https://github.com/juancavallotti/octo/commit/3102a15b6ff42acb25bf9876bb416b7890c377fc))
* **sql:** say which database access the key encryption is and is not for ([e9d5253](https://github.com/juancavallotti/octo/commit/e9d5253b2ca0e2a72b4413e4eca429ac9fe94828))
* **standalone:** comments stop describing the shells around this app ([5e63c5e](https://github.com/juancavallotti/octo/commit/5e63c5ec53c0a99992d83db05e90fb93933a5677))
* the branch is green, and don't test the supply chain ([6338d53](https://github.com/juancavallotti/octo/commit/6338d53f164401619fa8063efb04e750ae1b9072))
* the repository is the model again ([60562c0](https://github.com/juancavallotti/octo/commit/60562c02209de3f481a52eb0726a4be48d113a37))
* the repository is the model again ([49ed064](https://github.com/juancavallotti/octo/commit/49ed06451bebbcbd8ad343e01a80515d1f68a2d6))
* the write roles no longer default to everybody ([f3dc4ee](https://github.com/juancavallotti/octo/commit/f3dc4eec823c6503035eb416f180464b881cf00a))
* users and roles are owned by iam ([dc3f62f](https://github.com/juancavallotti/octo/commit/dc3f62f622e4cd82de5d6324c4d94b01228ee302))

## [0.11.2](https://github.com/juancavallotti/octo/compare/v0.11.1...v0.11.2) (2026-09-10)


### Features

* **desktop:** advertise the MCP endpoint, and reap our own ghosts ([e224823](https://github.com/juancavallotti/octo/commit/e2248235d0e7c04c465d4e0d6514b4b3c4133142))
* **desktop:** cross-compile octo and dolphin for packaging ([9f76f60](https://github.com/juancavallotti/octo/commit/9f76f606f005597d6eaeb47e88f926506155f8c1))
* **desktop:** Octo Desktop — the standalone editor as a macOS app ([269090c](https://github.com/juancavallotti/octo/commit/269090cdcd5dde2d735a53c2a018e7ab979f114e))
* **desktop:** open a folder, remember recents, switch vaults ([71360e8](https://github.com/juancavallotti/octo/commit/71360e8fffe7ba1b86118f3ec125372b71dc3ba1))
* **desktop:** package an unsigned macOS app ([4fa76e6](https://github.com/juancavallotti/octo/commit/4fa76e6466496a5adaa7ae82b76e26b23229ba9c))
* **desktop:** spawn the standalone server and load the editor ([930ddec](https://github.com/juancavallotti/octo/commit/930ddec6523cbcaaf2a00d45d636576aaddee0a4))
* **editor:** centre the view tabs on the header ([ae7a5b9](https://github.com/juancavallotti/octo/commit/ae7a5b9521dc42607a57a40cf65f709f48e85e0e))
* **editor:** copy the MCP endpoint from the console header ([5730a25](https://github.com/juancavallotti/octo/commit/5730a252c79cdf9f78511ff82d8eb453bc79784c))
* **editor:** double-click a component to bring the settings panel back ([4c80045](https://github.com/juancavallotti/octo/commit/4c80045994e9a2dd5a0701b9d4f21db17894f5a0))
* **editor:** gather the document's controls into a bar ([84a4067](https://github.com/juancavallotti/octo/commit/84a4067eabbe5ad1fc77a42a085c13657be6535e))
* **editor:** hide and show the panels from the header's corner ([59b995b](https://github.com/juancavallotti/octo/commit/59b995b0e2664159d1d22ceddf9a6fb88b80d6d0))
* **editor:** list the available icon names ([88f2f35](https://github.com/juancavallotti/octo/commit/88f2f357292d6b86e92aa85b6baad6ea57e21769))
* **editor:** move the CEL tester into the console ([c223bec](https://github.com/juancavallotti/octo/commit/c223becd8187e66d1e43087d2e79b0b4f5641fbb))
* **editor:** one workspace picker, two meanings ([fb62119](https://github.com/juancavallotti/octo/commit/fb62119c7a487a817a70c759bd2fea6c7e232d30))
* **editor:** put the workspace picker back on the left ([d7cf13a](https://github.com/juancavallotti/octo/commit/d7cf13aba0ca9b5c3d1e3a40d6e078a13b36b99c))
* **editor:** reveal the settings panel for anything that has settings ([12f934a](https://github.com/juancavallotti/octo/commit/12f934ad7fe89517a86a146a8ce3160d3862eca6))
* **orchestrator:** classify a project file by its path ([72a2103](https://github.com/juancavallotti/octo/commit/72a2103506ab016e97d9f63fb829c50a03384170))
* **orchestrator:** merge an integration's config files into one definition ([2ca5ed5](https://github.com/juancavallotti/octo/commit/2ca5ed5542867539092f3425be6758c42d5bcdf3))
* **orchestrator:** record who created and last changed each file ([b83ff1b](https://github.com/juancavallotti/octo/commit/b83ff1baab0ffdae701df1931d61a7aa21623cdb))
* **orchestrator:** store an integration as a tree of files ([836520f](https://github.com/juancavallotti/octo/commit/836520f8ff20a415d8379fc81ee62bcce8e5e2e5))
* **orchestrator:** store an integration's chosen icon ([73a937d](https://github.com/juancavallotti/octo/commit/73a937d567ace3de502fa1c91d26c805d9790946))
* **platform:** attribute resource writes to the signed-in user ([d8d100b](https://github.com/juancavallotti/octo/commit/d8d100be7dfcba21e1dd4b67576012dc8a072c53))
* **platform:** choose an integration's icon from a searchable picker ([c05bfee](https://github.com/juancavallotti/octo/commit/c05bfee767a219a10ffad6f81912d4c9a31047b1))
* **platform:** Dr. Octo's icon is choosable, and his own integration wears it ([df8af69](https://github.com/juancavallotti/octo/commit/df8af6948a9e70a6147e41884bd850a390d37ea7))
* **platform:** give Dr. Octo his own face ([0de34aa](https://github.com/juancavallotti/octo/commit/0de34aa43406b2f6ec648569668b0a9ae6f47d13))
* **platform:** let an integration carry an intentional icon ([093e082](https://github.com/juancavallotti/octo/commit/093e082b88cd5c11e926da56feb81ab2b4cee063))
* **platform:** prefer an integration's chosen icon over the derived one ([4e536ce](https://github.com/juancavallotti/octo/commit/4e536ce9607ac40cf002d5108514ca0a2f0b76e4))
* **platform:** rename the integration in the document bar ([54b9ea8](https://github.com/juancavallotti/octo/commit/54b9ea8c5689d7ba4bfab896cd9c4c6d5995b4d8))
* **platform:** say "Manage", and put the rare actions behind a ⋮ ([3837aa0](https://github.com/juancavallotti/octo/commit/3837aa02e2f310c350a878a72ad26aed4408026e))
* **standalone:** health and vault routes ([0090b92](https://github.com/juancavallotti/octo/commit/0090b9234730ebdc9c30c31f979700bfc6a4267b))
* **standalone:** move the folder chip to the desktop shell's corner ([0f8f04d](https://github.com/juancavallotti/octo/commit/0f8f04d96e8dcb2a64a5808a60904a535feab790))
* **standalone:** rename the open file from the document bar ([a2c6ef5](https://github.com/juancavallotti/octo/commit/a2c6ef5879f1a2da84162c5580f3d29862700a0e))
* **standalone:** report how many flows are running ([c48a8f1](https://github.com/juancavallotti/octo/commit/c48a8f1528fca5e856e19c2cfd744c92502388ae))
* **standalone:** show which folder the editor is serving ([483647e](https://github.com/juancavallotti/octo/commit/483647e04ba99fd24eadb0817cfe065691878be1))


### Bug Fixes

* decide networked by the address the host injects, not by an HTTP_PORT declaration ([a42b230](https://github.com/juancavallotti/octo/commit/a42b23020df4f2ac032d5429ec2c268cba23b97e))
* **desktop:** address the review findings ([1ee10d5](https://github.com/juancavallotti/octo/commit/1ee10d56c0d7c14eb31c7e4f0753371b647cc699))
* **desktop:** don't sign local builds with whatever cert is lying around ([bf8731c](https://github.com/juancavallotti/octo/commit/bf8731ccb6c9cd14560f5c8c0abdcfd7e8ad933a))
* **desktop:** leave room for the macOS traffic lights ([e233db0](https://github.com/juancavallotti/octo/commit/e233db0a9636badf541668ab581a08c20a29ad67))
* **desktop:** validate both arguments before uploading either secret ([e948707](https://github.com/juancavallotti/octo/commit/e948707e07083bfec27308cebac351d899cc9609))
* **dev:** run the dev image in the local cluster, not the production one ([ce02198](https://github.com/juancavallotti/octo/commit/ce02198e29e52b551a27f848aa69c796c0117602))
* **dev:** start a stopped cluster, and import only the missing images ([33447c7](https://github.com/juancavallotti/octo/commit/33447c73172b54967e905f964ecbf17bfb04966c))
* **editor:** three from review — stale tag, trapped clicks, silent copy failure ([1584936](https://github.com/juancavallotti/octo/commit/15849363caba6f2263de5c3fbe5dd8742945207a))
* **orchestrator:** decide networked by the address we inject ([92cb0fe](https://github.com/juancavallotti/octo/commit/92cb0fe209e99a0c0b21c46fff5b5257d867f4c3))
* **orchestrator:** repair a db_version row that has no version key ([2058c9d](https://github.com/juancavallotti/octo/commit/2058c9deafd17a771d0b282b14d06919edc88626))
* **platform:** put the ⋮ next to Manage ([1ee04a9](https://github.com/juancavallotti/octo/commit/1ee04a9518aed44d107d898387be50f380e26804))
* **platform:** redraw an integration's row when its icon changes ([3cc4729](https://github.com/juancavallotti/octo/commit/3cc4729feac047f0a1c6747a0a93dc85af9fb19a))
* **platform:** refuse to start dev when something else holds :3000 ([f30c423](https://github.com/juancavallotti/octo/commit/f30c4233a2bcbf0d9740fbf577693f066a582c6a))
* **standalone:** address the review findings ([44e4530](https://github.com/juancavallotti/octo/commit/44e453079308fcb4ff92e8c572d3e2b42b0b19be))
* **standalone:** apply the same networked rule to local runs ([031d19c](https://github.com/juancavallotti/octo/commit/031d19cf576c494d1b8679aa2d46925bfaab1de8))
* **standalone:** name a vault whose root has no basename ([4661fed](https://github.com/juancavallotti/octo/commit/4661fed63b1b7bb2ccc8e58c286667ccabef8f73))
* **standalone:** stop serving the vault's absolute path ([0e12ede](https://github.com/juancavallotti/octo/commit/0e12edec47721b2e7bfa9dbd83807d229df21e03))
* three from the PR review ([94f439e](https://github.com/juancavallotti/octo/commit/94f439e972421f4ac261f9611c631604ce30af79))


### Performance

* **dev:** stop rebuilding every image to start a dev session ([d9d97bb](https://github.com/juancavallotti/octo/commit/d9d97bbf39285bc97254d9526953d2eb274a7d79))
* **standalone:** stop shipping sharp in the standalone output ([416de76](https://github.com/juancavallotti/octo/commit/416de76b84988218b71c2734f4948ff3d2a19b22))


### Refactoring

* **editor:** drop the settings panel's toolbar ([d6f5aa2](https://github.com/juancavallotti/octo/commit/d6f5aa272e686c0b0a27d035b7f71a1ad9587a65))


### Documentation

* describe networked the way the code now decides it ([61428e5](https://github.com/juancavallotti/octo/commit/61428e5a1b11ad104b94411f5e8f9f18ee3b62a8))
* **desktop:** explain what the app is and where things live ([cb36eb3](https://github.com/juancavallotti/octo/commit/cb36eb3337ad2621c9a211bc64d535ff32affb70))
* **orchestrator:** say who reads the folder listing's definition ([b4bcbcb](https://github.com/juancavallotti/octo/commit/b4bcbcbc5c6814d48d8c3af0a4ecac149fe90a65))
* **platform:** describe an integration as a project of files ([e37d61f](https://github.com/juancavallotti/octo/commit/e37d61f9140dca93d4b529549137625a470523d8))
* **platform:** document setting an integration's icon ([88d692d](https://github.com/juancavallotti/octo/commit/88d692dfc2dcae06b2369b5c24c71a51c6d22ffe))
* **platform:** stop calling the definition the saved YAML ([818b8c0](https://github.com/juancavallotti/octo/commit/818b8c01e789ec09bf382740f29392d25c34cdba))
* say what makes a run networked, not half of it ([454ded1](https://github.com/juancavallotti/octo/commit/454ded112bef72412fce7bc78818877a4df06771))

## [0.11.1](https://github.com/juancavallotti/octo/compare/v0.11.0...v0.11.1) (2026-09-08)


### Features

* **agent:** teach Dr. Octo to create platform alerts ([c4dc224](https://github.com/juancavallotti/octo/commit/c4dc22477c2f6117ef66c65243fa781dac8aeb8d))
* **observability:** roll thinking tokens up into trace_summaries ([110f82c](https://github.com/juancavallotti/octo/commit/110f82c5fd2c22ece5adbfd3f72fd9f486faca1e)), closes [#262](https://github.com/juancavallotti/octo/issues/262)


### Bug Fixes

* **agent:** stop the troubleshooter on recovery notifications ([146fe8a](https://github.com/juancavallotti/octo/commit/146fe8a73283e32d76b7fc491f68abc1ecdaebc4))
* observability fixes, and Dr. Octo can create alerts ([#443](https://github.com/juancavallotti/octo/issues/443), [#262](https://github.com/juancavallotti/octo/issues/262)) ([f141e6f](https://github.com/juancavallotti/octo/commit/f141e6f31d07ca27ec98a904ee08b5253bbb0e5f))
* **runtime:** make ai-agent tool calls readable in the log viewer ([f3d62bd](https://github.com/juancavallotti/octo/commit/f3d62bdea9c78c4f7224493c52d4d90a86a89df2)), closes [#443](https://github.com/juancavallotti/octo/issues/443)
* the review findings ([5c0557b](https://github.com/juancavallotti/octo/commit/5c0557b2797100fda659c5daffc70661ad3ea434))


### Refactoring

* **agent:** collapse block chains in the troubleshooter flow ([de7c765](https://github.com/juancavallotti/octo/commit/de7c765ffdf6cac35e0aabdf4cc60be13e67dbc2))


### Documentation

* count four ways to run Octo, not three ([470ea24](https://github.com/juancavallotti/octo/commit/470ea24b7843e882550b37aec4d54a33099a3042))
* **diagrams:** keep the excalidraw sources, and render them here ([efc6b58](https://github.com/juancavallotti/octo/commit/efc6b5802614c887358261e6bb469a07cfdfab89))
* draw agent memory and the KV tiers ([a3517f8](https://github.com/juancavallotti/octo/commit/a3517f85cb7ddacbf044a369ba5b21b386119a7d))
* **getting-started:** unit-test a flow as part of the loop ([b6553e8](https://github.com/juancavallotti/octo/commit/b6553e8584ddf9a8062c2d0716846b14a87d62e3))
* **guides:** agentic self-healing, from an alert to a person in Slack ([c317786](https://github.com/juancavallotti/octo/commit/c317786ad4bfd5a14b1550578bb4489e08b4551d))
* **platform:** the self-healing loop, as one page ([3858bef](https://github.com/juancavallotti/octo/commit/3858bef99effc23da03787e52723af5d99018501))
* show the monitoring views ([f57dfc7](https://github.com/juancavallotti/octo/commit/f57dfc7bca45680be983c62150cd6036654e55cd))
* tidy ai ([8ceb061](https://github.com/juancavallotti/octo/commit/8ceb061fc6cf37d3c0798f31c7bac45c50c4b902))
* tidy deploy ([ed83966](https://github.com/juancavallotti/octo/commit/ed83966159f51a554ed22ee5f31be19d91d9b82d))
* tidy getting-started and concepts ([e1c649e](https://github.com/juancavallotti/octo/commit/e1c649e3628a7ea4630cd6dce7fd7437b1622f95))
* tidy guides ([15101d4](https://github.com/juancavallotti/octo/commit/15101d48550386b1609507092291fd662bf37af5))
* tidy platform and editor ([74894fc](https://github.com/juancavallotti/octo/commit/74894fc4c40e841df74c45ec5a8273e69360afa2))
* tidy reference ([9a2d4c0](https://github.com/juancavallotti/octo/commit/9a2d4c06c79129abca76eab8404095de2438c970))
* tidy runtime and extending ([b2db260](https://github.com/juancavallotti/octo/commit/b2db260f34b298355dd30bbdbe7fb09ee95b98c4))
* tidy testing ([ebb5514](https://github.com/juancavallotti/octo/commit/ebb5514d4a91445b7dc34be7078f2c8a9806d9c9))
* tidy the whole corpus, and start drawing it ([319927b](https://github.com/juancavallotti/octo/commit/319927b6f999b8bd2e93a15f3574b59216d9438f))

## [0.11.0](https://github.com/juancavallotti/octo/compare/v0.10.0...v0.11.0) (2026-09-07)


### ⚠ BREAKING CHANGES

* **observability:** drop the log action
* **observability:** prune alert evaluation history on the retention policy

### Features

* **agent:** Dr. Octo triages an alert and reports twice ([13389cd](https://github.com/juancavallotti/octo/commit/13389cd0948e537e400ab274b9056e017c6304e7))
* **agent:** the troubleshooter remembers what it has seen ([e7d37e8](https://github.com/juancavallotti/octo/commit/e7d37e8d6e5978cb20748f8714a1e8ec69f8bc7d))
* **helm:** lease RBAC for the observability service ([2a9c509](https://github.com/juancavallotti/octo/commit/2a9c50933dcd633f8ad17b337a375acf053c9013))
* **observability:** alert actions ([c6eac29](https://github.com/juancavallotti/octo/commit/c6eac2910ad6f76c47a5ac3312a8cbbd2dfbbfa7))
* **observability:** alert conditions ([ec57b5e](https://github.com/juancavallotti/octo/commit/ec57b5ee1770c1e07a04bd8b6fc5836e67273e36))
* **observability:** alert metric sources ([07af92e](https://github.com/juancavallotti/octo/commit/07af92eaf2ae6ace7de8db5cd4202f5100ba1093))
* **observability:** alert series, buckets and gap policy ([f880049](https://github.com/juancavallotti/octo/commit/f88004958358eecb88402f31d7a1ced83ff144ba))
* **observability:** alert state machine ([2c8b6d3](https://github.com/juancavallotti/octo/commit/2c8b6d3de0412d139152f8dec3707f041097b1b5))
* **observability:** alert store ([1b77866](https://github.com/juancavallotti/octo/commit/1b77866bacb47432a338e1f0a3c3ecda251f687d))
* **observability:** alerting HTTP API ([6112969](https://github.com/juancavallotti/octo/commit/6112969c1ffbaa23a1d10f01f126f3ce1eb1fa2b))
* **observability:** allow a thirty-second resolution ([5f9f23d](https://github.com/juancavallotti/octo/commit/5f9f23ddabbe735f437f6e4d4ee5f9a0d0a12c68))
* **observability:** composite watch evaluation ([b6e5c6b](https://github.com/juancavallotti/octo/commit/b6e5c6b8ed0e0152c7119572a3d93c65c810b80e))
* **observability:** drop the log action ([ffd5a95](https://github.com/juancavallotti/octo/commit/ffd5a958cba1ee5eb240ab9f5b484d25536dec39))
* **observability:** enforce a watch's cooldown in redis ([68646e6](https://github.com/juancavallotti/octo/commit/68646e6f123a00ab357befb1e6a3ee696d2c95c2))
* **observability:** leader election on a kubernetes lease ([c74dfe9](https://github.com/juancavallotti/octo/commit/c74dfe9b53641009b93661729a1d599ca8788f56))
* **observability:** let a topic action say who gets the report ([db4eae6](https://github.com/juancavallotti/octo/commit/db4eae60630afb08a914f80cb1b09b8d28c530fe))
* **observability:** one repeat rate, not two ([d10a37f](https://github.com/juancavallotti/octo/commit/d10a37fd13ec9b9c55aa2911ac395ac19b65b03a))
* **observability:** prune alert evaluation history on the retention policy ([b98ccb4](https://github.com/juancavallotti/octo/commit/b98ccb48a10105d2ff834e0581d65ac33c90273d))
* **observability:** the alert runner ([39b66de](https://github.com/juancavallotti/octo/commit/39b66de40020d87adbe4715f7a9203135156d5f3))
* **observability:** the cooldown is the repeat rate ([ecf4d43](https://github.com/juancavallotti/octo/commit/ecf4d43619f16baea4f372142dcbd05536a20fa0))
* one roll-out for the agent's pod settings, and the form state behind one Save ([9778a2d](https://github.com/juancavallotti/octo/commit/9778a2d8521e35b5cfc6f8c2839d638e629df0b4))
* **platform:** alerts client and server actions ([1ac67fc](https://github.com/juancavallotti/octo/commit/1ac67fc153335491e79ad7aaf1e889e316a09526))
* **platform:** ask what you are watching first, then work down ([88d3d6c](https://github.com/juancavallotti/octo/commit/88d3d6c84f5557471e7ff063ecf70c46aaedbc61))
* **platform:** decide on a screen whether Dr. Octo may fix things ([b6309e1](https://github.com/juancavallotti/octo/commit/b6309e12de40f6746fec224a075fdb4c38958329))
* **platform:** name the deployment on its metrics page ([784f854](https://github.com/juancavallotti/octo/commit/784f854398d61a90e16cc68e20371264d8e95ff0))
* **platform:** name the deployment on its metrics page ([7740dec](https://github.com/juancavallotti/octo/commit/7740dec44c89d97df3c244a216bd638f930ed00c))
* **platform:** offer the cooldown beside the other repeat rules ([d5840da](https://github.com/juancavallotti/octo/commit/d5840da0ae6cd6058c607abfc24d3b77de3b1dc4))
* **platform:** one card for the agent, and a checkbox for the permission ([99c31b3](https://github.com/juancavallotti/octo/commit/99c31b35379ef5cd1e9c4c490abba27439eb4a57))
* **platform:** one report rate, and call step 3 what it asks ([19eae7f](https://github.com/juancavallotti/octo/commit/19eae7f6afbdb7ecb71c9031146761eeb488405f))
* **platform:** pick metrics, choose spans, and name it last ([2fa8096](https://github.com/juancavallotti/octo/commit/2fa8096d12af5d49b4ae56a7b21ab58920ec63aa))
* **platform:** pin the agent panel, and halo it while he works ([66fd0da](https://github.com/juancavallotti/octo/commit/66fd0dacc2e22569f1532bd8d16b142e066c4774))
* **platform:** shrink the top bar to icons when the panel takes its room ([3a6f5e9](https://github.com/juancavallotti/octo/commit/3a6f5e944e40c5ac3a5ffb68c75ea04875f3cde8))
* **platform:** the alerts tab ([b73a0ed](https://github.com/juancavallotti/octo/commit/b73a0eda73e3da91ff14537eaa986b2990f3e165))
* **sql:** alerting tables ([1d880c8](https://github.com/juancavallotti/octo/commit/1d880c8d7bc8e80a008cc4784d288cc8a262102a))
* **sql:** give a watch a cooldown ([aa6afff](https://github.com/juancavallotti/octo/commit/aa6afff54e8acecb9d33520a76ce484807111419))


### Bug Fixes

* **agent:** log what the events actually carry ([a22863f](https://github.com/juancavallotti/octo/commit/a22863f76b1c35ef357727358cfccfe570271abd))
* **agent:** one report, rendered, and act on a fault that is already known ([1a23b36](https://github.com/juancavallotti/octo/commit/1a23b36252b114ca9b63a7f41d54364d6bc9657c))
* **agent:** the troubleshooting skill had taken email-reports' alias ([c0cbe87](https://github.com/juancavallotti/octo/commit/c0cbe876eb2446356aafd3f1a6eace31ba09a4a3))
* **observability:** four ways a reading could be wrong and look fine ([c201f51](https://github.com/juancavallotti/octo/commit/c201f51244e2af4c78017fdaf17fcece13f15fe8))
* **observability:** hold a ratio to the same sample floor as everything else ([f1ce1b0](https://github.com/juancavallotti/octo/commit/f1ce1b047f965bc5ef0497c30e6317f380451756))
* **observability:** omit a window nothing measured ([0baf9df](https://github.com/juancavallotti/octo/commit/0baf9df43149d06fa1fbd06af6a9918eceb4d629))
* **observability:** refuse pod-stat data too coarse to answer ([c64bba7](https://github.com/juancavallotti/octo/commit/c64bba7894d3a70a6ac7f89b742cdeac7408286a))
* **observability:** retire a watch whenever it is saved disabled ([3cf8662](https://github.com/juancavallotti/octo/commit/3cf8662a0b864b88d7327fa4fac7c418514c46a6))
* **observability:** the review findings on the probes ([6f40de3](https://github.com/juancavallotti/octo/commit/6f40de350fe7c4ce359adff45e45ed3c37e9ecc2))
* one .env at the root, and never inside an image ([b457b23](https://github.com/juancavallotti/octo/commit/b457b233a3d394c6ec326579b808b9496a01fafd))
* one .env at the root, and never inside an image ([c220305](https://github.com/juancavallotti/octo/commit/c220305e57f26cb8e32cab0fb8b1049a78c3e862))
* **platform:** give the watch page its confirm dialog ([f01e9be](https://github.com/juancavallotti/octo/commit/f01e9bea89aeb96340088d5a00ecba6f5abcc15e))
* **platform:** list what is deployed, not what has already reported ([d4e6294](https://github.com/juancavallotti/octo/commit/d4e6294eef1b742e3deddd38b4bf3b6fc24bfd45))
* **platform:** mark a quiet app with a pill, on a signal that means something ([0f0c9d4](https://github.com/juancavallotti/octo/commit/0f0c9d4d2ef04f553170c4ada5d4c9a6be99183d))
* **platform:** only call a watch muted while the mute lasts ([4086677](https://github.com/juancavallotti/octo/commit/4086677bebb66eab3da1e3423be5d0487f63427f))
* **platform:** save what changed, and stop losing edits to a reload ([7b60f28](https://github.com/juancavallotti/octo/commit/7b60f286e58f5cfa601ee9358679445ad40c0d0f))
* **platform:** show a topic's real name, and stop autofill going white ([570c44d](https://github.com/juancavallotti/octo/commit/570c44d23f7a733c2d15a981aeaad6fe64c172ae))
* **platform:** stop a docked panel from crushing the page on a narrow window ([ffd4a4c](https://github.com/juancavallotti/octo/commit/ffd4a4cb3e37b9ead5358ba92cf0814a99828603))
* **platform:** the review findings on the alerts tab ([a933a30](https://github.com/juancavallotti/octo/commit/a933a309d64bbb7df241daa5a239ea23850f5250))
* **platform:** update the retention client test for the third window ([81b7a94](https://github.com/juancavallotti/octo/commit/81b7a9483e7630072b2364fb5d7c898fbc5ed8c7))
* the review findings that held up ([5d7e710](https://github.com/juancavallotti/octo/commit/5d7e71065790282bb97c060068f7379026ceec2d))


### Refactoring

* one Save for the platform agent page ([971b0c2](https://github.com/juancavallotti/octo/commit/971b0c2382ab1b880999fb1cf1a24e539cbd4768))
* **platform:** hoist the agent page's state into one provider ([e1c3cc2](https://github.com/juancavallotti/octo/commit/e1c3cc2481216043d8b6b64fdcbae03e4091beb9))
* **platform:** one Save for the agent page ([7f5a496](https://github.com/juancavallotti/octo/commit/7f5a4967c47443510cc0c1cebfc70c89a25a7679))


### Documentation

* **agent:** ask the operator once, not three times ([f1b3353](https://github.com/juancavallotti/octo/commit/f1b33531dda2cc35e57f5a24eef7737483d6763f))
* **platform:** alerting ([4b8ec2d](https://github.com/juancavallotti/octo/commit/4b8ec2d64a138ae94fe64040da3f02aa5b8e8b2a))
* **platform:** the shape a topic action puts on the wire ([9536727](https://github.com/juancavallotti/octo/commit/953672767ee1f434ceea4027d06e92a4f68f922b))

## [0.10.0](https://github.com/juancavallotti/octo/compare/v0.9.1...v0.10.0) (2026-09-06)


### ⚠ BREAKING CHANGES

* **runtime:** types.BlockConfig no longer carries typed slot fields, and core/internal/engine is now core/engine. Flow YAML is unchanged.
* **orchestrator:** hand deployments OBSERVABILITY_URL, not LOGS_URL
* rename the logs module to observability

### Features

* chart pod stats in the platform ([e41e484](https://github.com/juancavallotti/octo/commit/e41e48421a1d25c63cbaf2aaf956512ec1cea671))
* **deploy:** collect pod stats on the cloud release ([de78113](https://github.com/juancavallotti/octo/commit/de78113b46a31c158dbf70a77a50b97e4df82dbe))
* **helm:** collect pod stats on the local cluster ([a75303f](https://github.com/juancavallotti/octo/commit/a75303f5cde02d5f0b67d603dbbb48f35d8f24a8))
* **helm:** ship the pod stats sidecar ([052e05b](https://github.com/juancavallotti/octo/commit/052e05b159f4e26c8faac7b1e505fb0af71d4692))
* **logs:** join pod stats against their dictionary ([760381a](https://github.com/juancavallotti/octo/commit/760381af4977b5e45d5ef7801a6abc9581ada61d))
* **logs:** mirror the pod stats wire format ([19ea601](https://github.com/juancavallotti/octo/commit/19ea601165e22917ff0f2138c943a71b73084a3e))
* **logs:** read pod stats rows from redis ([44b29c8](https://github.com/juancavallotti/octo/commit/44b29c8d3472541321b9474d6c40ca4a04f2ea2a))
* **logs:** serve the pod stats query API ([f577d9e](https://github.com/juancavallotti/octo/commit/f577d9e5d05122550072c032b60e00ca34a0bb84))
* **observability:** serve the storage report ([8ff7439](https://github.com/juancavallotti/octo/commit/8ff74399eb727eadccd16f73a0a8149fec0e1aad))
* **orchestrator:** inject the pod stats sidecar ([a02effb](https://github.com/juancavallotti/octo/commit/a02effb1aa3ec1aaa1405dde252d16421905a30f))
* **platform:** add a pod stats client to the BFF ([ed16e9e](https://github.com/juancavallotti/octo/commit/ed16e9e14b90bf2bfd67196bb47494ee11156513))
* **platform:** add time-series chart primitives ([eaf51d6](https://github.com/juancavallotti/octo/commit/eaf51d66f81e7a438adc64b043398c3955af01ad))
* **platform:** chart a deployment's cpu and memory ([5bc4d35](https://github.com/juancavallotti/octo/commit/5bc4d35fa28fd41df2269d641a1daf0606461ae3))
* **platform:** chart every metric a deployment reports ([318c432](https://github.com/juancavallotti/octo/commit/318c432bc5e3e564413e09e99fe20b95f0dce716))
* **platform:** keep the metrics page live ([4badccc](https://github.com/juancavallotti/octo/commit/4badccccb74fb807cb504a14e45e68b2d74ebfe2))
* **platform:** make Deployments the Metrics tab ([06891ce](https://github.com/juancavallotti/octo/commit/06891ceae5562aa3c25e1db99224da126cbdf682))
* **platform:** make the metrics views the two stored tiers ([eec4c80](https://github.com/juancavallotti/octo/commit/eec4c80e64cee27e98ec7ffdd4fcc469d18d7d3c))
* **platform:** name the views after the tiers and deduce their reach ([c954a2f](https://github.com/juancavallotti/octo/commit/c954a2f3795ee511df310376f474950f852cc8cc))
* **platform:** show a five-minute sparkline on each deployment ([ecdcf96](https://github.com/juancavallotti/octo/commit/ecdcf964ebc559ffc1cbbc900456cd5aac166cb5))
* **sidecars:** add the pod stats sidecar binary ([dd2ee56](https://github.com/juancavallotti/octo/commit/dd2ee56cd47559a27f2c0df87608656d70261b05))
* **sidecars:** publish pod stats to redis ([34066be](https://github.com/juancavallotti/octo/commit/34066be88c14a4f3ea235fcae92e5e8008c0f558))
* **sidecars:** roll pod stats up into tiers ([af1bd30](https://github.com/juancavallotti/octo/commit/af1bd3050aa316a9ebf98c0d5908f4a0cdc5ddab))
* **sidecars:** scrape and model runtime metrics ([95dade2](https://github.com/juancavallotti/octo/commit/95dade28466913fa6aeb40a52f4a95c74d81b09d))


### Bug Fixes

* **ai:** refuse an embedding response that does not match the request ([2902694](https://github.com/juancavallotti/octo/commit/2902694725a466544b341e82d24fd9fc096be073))
* **logs:** address the review findings on the pod stats read API ([1c1341d](https://github.com/juancavallotti/octo/commit/1c1341d43bee9031b92bc33fe11d452fea98c514))
* **logs:** give a label set an unambiguous key ([76bf50a](https://github.com/juancavallotti/octo/commit/76bf50a285d44c659a9bdf35b686b4ef0300defa))
* **logs:** report a truncated pod list from the metrics catalogue ([c85133b](https://github.com/juancavallotti/octo/commit/c85133bbc0d0621fde0affdfad888b53f279d6b3))
* **platform:** keep the chart when only the pod list fails ([ec20a65](https://github.com/juancavallotti/octo/commit/ec20a65e409fef536351286039bd400e1219bce9))
* **platform:** keep two pods' info labels distinct, and time the sparkline ([946a7e4](https://github.com/juancavallotti/octo/commit/946a7e486e078b393178c4827ca0e434292b44a6))
* **platform:** make a sparse chart visible, and give the local live tier reach ([112b9b1](https://github.com/juancavallotti/octo/commit/112b9b192a444945333d0013497c75877b790a68))
* **platform:** make the deployment sparkline readable ([628d027](https://github.com/juancavallotti/octo/commit/628d0271312c54d1c7c40ce0cedc2e669024d7e9))
* **platform:** stop calling one reading unchanged, and key label sets safely ([863c41f](https://github.com/juancavallotti/octo/commit/863c41f1f13d5da79cceab0f01e8235fc5993f9f))
* **sidecars:** address the review findings on the stats sidecar ([8f4ee66](https://github.com/juancavallotti/octo/commit/8f4ee66ec24ea9c685e108925c7a17dc2fc1d3ce))
* **sidecars:** refuse truncated scrapes and stamp buckets correctly ([1fc2f71](https://github.com/juancavallotti/octo/commit/1fc2f71ef928efde7cc62046390981931dc91b13))
* **sidecars:** store gaps as null rather than failing the write ([22df274](https://github.com/juancavallotti/octo/commit/22df2742fc8bea984b6fbe15738f8d7fc0cb954d))


### Refactoring

* **agent:** call Dr. Octo's stored-history tools observability tools ([273b003](https://github.com/juancavallotti/octo/commit/273b003744b6b1e12e3aef41b0860e75a2b49663))
* **logs:** pass redis to the server wiring ([6685c7d](https://github.com/juancavallotti/octo/commit/6685c7dc376fdd950ccd597e26990bc1624e43e8))
* **orchestrator:** hand deployments OBSERVABILITY_URL, not LOGS_URL ([85a5f80](https://github.com/juancavallotti/octo/commit/85a5f8083ef36ded4c029785bbb43981fda9a026))
* **platform:** draw the metrics charts with recharts ([2454517](https://github.com/juancavallotti/octo/commit/2454517f53ca6435d913fdc0b4e40ed10478b4bd))
* rename the logs module to observability ([e243424](https://github.com/juancavallotti/octo/commit/e243424e3c656753766b8e81573c859bea810f34)), closes [#251](https://github.com/juancavallotti/octo/issues/251)
* **runtime:** build every block through the registry ([e24f97f](https://github.com/juancavallotti/octo/commit/e24f97fea589be7e727e3b0f73aa591cfbe6cc15))


### Documentation

* **agent:** say what allowMethods on the observability tool actually guards ([0370dbe](https://github.com/juancavallotti/octo/commit/0370dbec8da47f3fcd8e8eb3f1852d5f08e811c8))
* describe blocks with sub-flows as ordinary blocks ([a4887b6](https://github.com/juancavallotti/octo/commit/a4887b6f22609bcdc74b15bf7c75e4be22c08ac7))
* describe the observability service under its name ([343622d](https://github.com/juancavallotti/octo/commit/343622d66f30b75fdb11687181512e5c60d41b5d)), closes [#251](https://github.com/juancavallotti/octo/issues/251)
* document the pod stats read API ([5fd81e1](https://github.com/juancavallotti/octo/commit/5fd81e1fdf91ee8496124fae46d3fbc89bba9a38))
* document the pod stats sidecar ([b859d8a](https://github.com/juancavallotti/octo/commit/b859d8a85f8e57f55eb021012b88f8ab000f8b3d))
* show pod stats in the platform ([71e741f](https://github.com/juancavallotti/octo/commit/71e741f9c8d28759f924494ae6d602b3cb275081))

## [0.9.1](https://github.com/juancavallotti/octo/compare/v0.9.0...v0.9.1) (2026-09-03)


### Features

* **agent:** give Dr. Octo a web_extract tool ([14970b2](https://github.com/juancavallotti/octo/commit/14970b291667f4a11b904a7bec82680fbc5fc635))
* **agent:** give Dr. Octo a web_extract tool ([7c192e8](https://github.com/juancavallotti/octo/commit/7c192e8f99f2a723a58316e3c330fe9d72c4e7b8))
* **agent:** keep Dr. Octo to its own remit ([ec9aa6d](https://github.com/juancavallotti/octo/commit/ec9aa6db8f9934a9a7e3897360bee64a2f63e20b))
* **agent:** keep Dr. Octo to its own remit ([6cc70fc](https://github.com/juancavallotti/octo/commit/6cc70fc46dd80b9c850c6fcd80f3e97f8fb1e506))
* **parallel:** a web-extract block ([9e44f04](https://github.com/juancavallotti/octo/commit/9e44f041e60b983fe257a594d4a60eae24f0237d))

## [0.9.0](https://github.com/juancavallotti/octo/compare/v0.8.12...v0.9.0) (2026-09-01)


### ⚠ BREAKING CHANGES

* **terraform:** modules/helm-release no longer accepts postgres_password, auth_secret, oidc_client_secret, kv_encryption_key, dev_run_hash_secret or embeddings_api_key. Callers outside this repo create the Secrets themselves (or call modules/octo-secrets) and pass the references instead. The release root now creates its own namespace, so an existing k3s installation whose namespace Helm created must import it first — see docs/deployment.md.

### Features

* **agent:** ask before Dr. Octo searches the web ([70968cf](https://github.com/juancavallotti/octo/commit/70968cfdb0e88bb35eaee8351769ff9f27cf8831))
* **ai-agent:** a person in the loop of a tool call ([9286af1](https://github.com/juancavallotti/octo/commit/9286af14f3fcd4e557f512ad8f633d7e80f0ef49))
* **expr:** a CEL scope for one tool call ([1210683](https://github.com/juancavallotti/octo/commit/12106832c1daa306c079f92be48088eff83a9195))
* **helm:** read the editor's auth credentials from a Secret you own ([9760636](https://github.com/juancavallotti/octo/commit/9760636038fb63980081d209e2dba83cfcf16bb7))
* **platform:** answer Dr. Octo's web search from the panel ([59434ff](https://github.com/juancavallotti/octo/commit/59434ff693dbf29b52832896db8104edb062c4aa))
* **platform:** ask before Dr. Octo searches the web ([7bcd0ea](https://github.com/juancavallotti/octo/commit/7bcd0eacc365552095f9861a66ed9da324a57096))
* **terraform:** install the generated credentials into the cluster ([a270876](https://github.com/juancavallotti/octo/commit/a270876d975d875c7305b225d445dbdb733870a6))
* **terraform:** pass secret references to the chart, never values ([3a1c25e](https://github.com/juancavallotti/octo/commit/3a1c25ebe5941c52aaea07ed26525790a30e9d7e))


### Bug Fixes

* **ci:** build the paas images natively, one runner per architecture ([d653300](https://github.com/juancavallotti/octo/commit/d6533007e27f8072dfa206d228053b9c302ed77d))
* **ci:** publish every chart image, and build them natively per architecture ([27b896d](https://github.com/juancavallotti/octo/commit/27b896ddd56a7cbaeda95c93f3a0b0be3a520a33))
* **ci:** publish the embedding server image ([af65249](https://github.com/juancavallotti/octo/commit/af652490e781aabd21b80fd6005f6d2bc8fe80bf))
* hold every credential in a Secret, not in Helm values ([b5ed38f](https://github.com/juancavallotti/octo/commit/b5ed38f04d089412f331827167dfff2a3eec61de))
* **platform:** make an answer say whether it was sent ([dc30b86](https://github.com/juancavallotti/octo/commit/dc30b861cd4f90972dc4ab2d4a56f4a42db5dfc9))
* **platform:** open the chip when the question arrives ([59f5a30](https://github.com/juancavallotti/octo/commit/59f5a30e4bb5f2cecea98d3076d491be81923f4d))
* **terraform:** name the credential Secrets clear of the chart's own ([f267c6a](https://github.com/juancavallotti/octo/commit/f267c6a3662a385b16b42fa96449f6ed213a8ea8))
* **terraform:** resolve Secret counts at plan time, not from the credentials ([588594d](https://github.com/juancavallotti/octo/commit/588594dd2636b3b55ee268c1cc92554510d26694))


### Refactoring

* **helm:** resolve the embeddings Secret through helpers ([bd1a89b](https://github.com/juancavallotti/octo/commit/bd1a89bf9f3d731fcba79cd46df6420eef48fb90))


### Documentation

* add an end-to-end Kubernetes install guide ([06ced61](https://github.com/juancavallotti/octo/commit/06ced615faafb99b9ca4ec73bb2a0e501c960ffa))
* **ai:** tool authorization, and the sample that runs it ([d53f302](https://github.com/juancavallotti/octo/commit/d53f3020e8297447f1624fea5be53e22c575ba18))
* describe every credential as a Secret reference ([8362253](https://github.com/juancavallotti/octo/commit/836225331eddc5eaed8d1d023422328bef2e8e8c))
* **guides:** a human-in-the-loop guide, and a gate that has no hole in it ([0ade556](https://github.com/juancavallotti/octo/commit/0ade55643799ec7c4771c4458846c8af701535d8))
* **platform:** point the guide at the agent that uses it ([05a816b](https://github.com/juancavallotti/octo/commit/05a816bb8945737bbf228cb6cf00f20a6d07c35f))

## [0.8.12](https://github.com/juancavallotti/octo/compare/v0.8.11...v0.8.12) (2026-09-01)


### Features

* add the Parallel connector, with verified async webhooks ([09181e3](https://github.com/juancavallotti/octo/commit/09181e3e25fccc8e6dadf8c1f5972025ac0d61a7))
* add the Tavily connector for agentic web search ([2cd35fb](https://github.com/juancavallotti/octo/commit/2cd35fb477bb5766fa843f0f90c9770e7c61f463))
* **agent:** give Dr. Octo a web_search tool ([6be6e7d](https://github.com/juancavallotti/octo/commit/6be6e7d137c113f89d82b34e07b18cdde0aca82d))
* **editor:** add the Parallel brand icon ([de2e1e3](https://github.com/juancavallotti/octo/commit/de2e1e3dfdc75cff8934aebe51c46c447d7f3e6a))
* **editor:** add the Tavily brand icon ([50fc05a](https://github.com/juancavallotti/octo/commit/50fc05af967ac76ceb908780ef29f64d5c036c57))
* **helm:** reference the KV and dev-run keys from an existing Secret ([f0e69e8](https://github.com/juancavallotti/octo/commit/f0e69e8d0c2f99c092736a9656a6fd0239be19b1))
* **helm:** reference the KV and dev-run keys from an existing Secret ([cb940f4](https://github.com/juancavallotti/octo/commit/cb940f409403f4f0ff5aa694cdbb80bd7acaa92f))
* **orchestrator:** bind the web search key onto the agent ([e6135ca](https://github.com/juancavallotti/octo/commit/e6135caa26e211602dbff89674d3ac71a20ddff0))
* **orchestrator:** store a site-wide web search API key ([b208ef0](https://github.com/juancavallotti/octo/commit/b208ef04ceaea3a0f6270e325d3134fb538986ee))
* **parallel:** add the parallel connector and parallel-search block ([7260ff9](https://github.com/juancavallotti/octo/commit/7260ff9ffee13a924880372cdd6e1ea666039962))
* **parallel:** add the parallel-task-run block ([adfd2b9](https://github.com/juancavallotti/octo/commit/adfd2b9ce486d587393d239b51d4cb2909dcb7bc))
* **parallel:** verify inbound webhook signatures ([9a744ff](https://github.com/juancavallotti/octo/commit/9a744ffde7e707b85cd6e7129342b53904b2bc48))
* **platform:** administer the web search key ([9149ff7](https://github.com/juancavallotti/octo/commit/9149ff77cdee084ff90e0f7a2cac360c5bf27da6))
* **tavily:** add the extract, crawl and map blocks ([85a15dc](https://github.com/juancavallotti/octo/commit/85a15dc0534040acf2d13889a373c706a73c576b))
* **tavily:** add the tavily connector and tavily-search block ([2a42f6d](https://github.com/juancavallotti/octo/commit/2a42f6d956eb8a654f759d32e8266485e32e9e05))
* web search for Dr. Octo, through Parallel ([3df9f59](https://github.com/juancavallotti/octo/commit/3df9f59af82eae97881f86457a7f4425298688ae))


### Bug Fixes

* **helm:** refuse an inline key beside its existingSecret ([b4b4825](https://github.com/juancavallotti/octo/commit/b4b48254abc6262d713644140ba0ffdcb05ea6bf))
* **orchestrator:** remove the web search secret when the key is cleared ([419e388](https://github.com/juancavallotti/octo/commit/419e388ca3c05ec52d96d02d2ac31dadb1d12a57))
* **parallel:** keep the status code when an error body is not JSON ([fa12c2c](https://github.com/juancavallotti/octo/commit/fa12c2cb21a748c0855cb79523f7606238e42fdd))
* **parallel:** send the search result knobs under advanced_settings ([8de1c26](https://github.com/juancavallotti/octo/commit/8de1c26beebd673286e6a9c1f018eb7c6ab8b236))
* **parallel:** wrap output_schema, and report an unparseable webhook body ([812ae23](https://github.com/juancavallotti/octo/commit/812ae23c59701b97ebe14ede72241ab707976fee))
* **tavily:** document country as a name, not an ISO code ([76c4fd0](https://github.com/juancavallotti/octo/commit/76c4fd0618caeb2b626ea77e4fa436fee6904e58))
* **tavily:** keep the status code when an error body is not JSON ([53bec68](https://github.com/juancavallotti/octo/commit/53bec684e05c75a9a71a89e5d6eae187ed40d01e))


### Documentation

* **agent:** document the parallel connector and its blocks ([59e284a](https://github.com/juancavallotti/octo/commit/59e284a5f63b340748d1b3bab5c05713d3ffaff2))
* **agent:** document the tavily connector and its blocks ([0210469](https://github.com/juancavallotti/octo/commit/02104699de864d2fa9b22b5bd3d95288644881da))
* **helm:** say which part of an existingSecret stays out of the release history ([58fd9ac](https://github.com/juancavallotti/octo/commit/58fd9ac1717cd7dd917e206f95f15ea283cfcfc1))

## [0.8.11](https://github.com/juancavallotti/octo/compare/v0.8.10...v0.8.11) (2026-08-29)


### Features

* **platform:** record which octo a deployment was put on ([de7db61](https://github.com/juancavallotti/octo/commit/de7db618a117d2c6e4176bae82e9ce2c2ea57219))
* **platform:** record which octo a deployment was put on ([2a0f4f2](https://github.com/juancavallotti/octo/commit/2a0f4f2d493c30ed03a4adf289bd589ec6ba2a60))

## [0.8.10](https://github.com/juancavallotti/octo/compare/v0.8.9...v0.8.10) (2026-08-29)


### Bug Fixes

* **agent:** let Dr. Octo report the name he gives a conversation ([b7f0041](https://github.com/juancavallotti/octo/commit/b7f00418c113273a9573b506b85868a700f0fb29))
* **agent:** let Dr. Octo report the name he gives a conversation ([9ef0dcf](https://github.com/juancavallotti/octo/commit/9ef0dcf5ec4e6d2c3f0d20814173fb42349983bc))
* **platform:** do not show a digest where the runtime version goes ([402b21b](https://github.com/juancavallotti/octo/commit/402b21baa2f964bc06119d63b054802ca505e392))
* **platform:** do not show a digest where the runtime version goes ([5eae61a](https://github.com/juancavallotti/octo/commit/5eae61a57dc05abeac5ad08d78d61191d34faef3))

## [0.8.9](https://github.com/juancavallotti/octo/compare/v0.8.8...v0.8.9) (2026-08-29)


### Features

* **core:** export NoopKV and ErrNoKV ([12372dd](https://github.com/juancavallotti/octo/commit/12372dd5f01e94b8a123d76ae43de13120509637))
* **editor:** fit on whichever axis has run out first ([0b7282c](https://github.com/juancavallotti/octo/commit/0b7282c8dc292510fff51b898d2cb5544e6af994))
* **editor:** pure zoom arithmetic for the canvas ([04ee541](https://github.com/juancavallotti/octo/commit/04ee541e253278b18877234f28fa6d73e58891fb))
* **editor:** zoom the flow canvas ([53ece62](https://github.com/juancavallotti/octo/commit/53ece6228942686b0dcece982532b3e7b7ae84d0))
* **editor:** zoom the flow designer canvas ([4694ad6](https://github.com/juancavallotti/octo/commit/4694ad6214e2f3a98276249829c4c1eab6ef310c))
* **platform:** add a searchable app picker ([6b9f8ae](https://github.com/juancavallotti/octo/commit/6b9f8aeefa47364615acf585b647918238a299bb))
* **platform:** draw the trace waterfall at a constant time scale ([859919b](https://github.com/juancavallotti/octo/commit/859919bc3c75bc1bab5b41568733f2fb3b14666c))
* **platform:** draw the waterfall at a constant time scale ([5d32b99](https://github.com/juancavallotti/octo/commit/5d32b9966bcf567ffafe94219aae4e9e5e3fb064))
* **platform:** lay the deployments page out two up ([77049dc](https://github.com/juancavallotti/octo/commit/77049dcda4d8bb592534acbbe57b8ac168f913d5))
* **platform:** name the conversation, and let one be thrown away ([21aed47](https://github.com/juancavallotti/octo/commit/21aed47e2ac6308672661f754c953ccb44cf0cbf))
* **platform:** name the conversation, and let one be thrown away ([f4a93db](https://github.com/juancavallotti/octo/commit/f4a93db754e9aca6f5313faf0c44612e722f48c9))
* **platform:** put MCP beside the dashboard title ([943b1a1](https://github.com/juancavallotti/octo/commit/943b1a1055af6acb54474320678ee314a15fb3ee))
* **platform:** search the secrets, and say which are in use ([1f80835](https://github.com/juancavallotti/octo/commit/1f80835a6a159f227e7bc1bf3b47930e6f1821cc))
* **platform:** show models and mark agent tool calls ([a35dec6](https://github.com/juancavallotti/octo/commit/a35dec66436a82bf4873129ac4b94074d21e972b))
* **platform:** show which octo runtime a deployment is on ([5d9f517](https://github.com/juancavallotti/octo/commit/5d9f517799e9e9de43b363e764d91c2b59b130a7))
* **runtime:** frame the ready banner, and say what is serving ([cede444](https://github.com/juancavallotti/octo/commit/cede4447eba3132a0036cccad669674b4447d961))
* **services/api:** a conformance harness for the published contract ([f3ccfc2](https://github.com/juancavallotti/octo/commit/f3ccfc2e2a7e75ce902e1ad2f694eae8ad41954c))
* **services/api:** agent memory ([7aa2327](https://github.com/juancavallotti/octo/commit/7aa2327c4e7be8d53882ef8266bf9e29265d9c75))
* **services/api:** batched trace and log shipping ([8c77a35](https://github.com/juancavallotti/octo/commit/8c77a35f38b75e96eef8893928f2b5597747e9d2))
* **services/api:** fail-fast leases ([e72081b](https://github.com/juancavallotti/octo/commit/e72081bc2faadff9c80641142627d561c5e2d052))
* **services/api:** KV, secrets and resources ([51f7c82](https://github.com/juancavallotti/octo/commit/51f7c8200d9ce50d9555314e2176815844fa47de))
* **services/api:** leader election by campaign polling ([73af365](https://github.com/juancavallotti/octo/commit/73af3651a700276a849dba40e46528a08438c8cf))
* **services/api:** message wire format ([ec18781](https://github.com/juancavallotti/octo/commit/ec18781607f87ab2ef5d66c289ad332857440b85))
* **services/api:** module scaffold, config and discovery ([e6f33f0](https://github.com/juancavallotti/octo/commit/e6f33f0b5b8526e16c9f7d6af2a34977490f2339))
* **services/api:** queues with long-poll receive and ack/nack ([942df47](https://github.com/juancavallotti/octo/commit/942df47c6cbd3e747d7f43f8154cb4c4e9b9913f))
* **services/api:** the platform API contract, and octo openapi ([b4e98c8](https://github.com/juancavallotti/octo/commit/b4e98c8c7ff1c2713eab1c1d34dddcddbf215a1a))
* **services/api:** topics with per-subscriber subscriptions ([54f6836](https://github.com/juancavallotti/octo/commit/54f6836dc32909e4c3ff2f95886fbb01605a7d6f))
* **services:** let a module bring its own CLI commands ([d37f357](https://github.com/juancavallotti/octo/commit/d37f35766058c3700550b58c05f47f569b5fa504))
* **util:** add @octo/util with a ranked string search ([fb7612b](https://github.com/juancavallotti/octo/commit/fb7612b1be03c51aa7523c4c2b795db51573e051))


### Bug Fixes

* **editor:** keep drag and drop accurate under zoom ([9c39088](https://github.com/juancavallotti/octo/commit/9c39088adebaed8ffd3d3f27d72586db2e25553c))
* **editor:** refuse a zoom change while a block is being dragged ([e391cbb](https://github.com/juancavallotti/octo/commit/e391cbb34eb4de95e569b80c955572dcf0c859ca))
* **infra:** pre-pull the embeddings image on the node ([4fa3b63](https://github.com/juancavallotti/octo/commit/4fa3b6337920a29edc966e349120b720cb475320))
* **infra:** pre-pull the embeddings image on the node ([3fad674](https://github.com/juancavallotti/octo/commit/3fad674de47c073d09ea9c967da56cb94dd67f94))
* **platform:** address the review of the app picker ([0d05212](https://github.com/juancavallotti/octo/commit/0d05212b61ff422d310812763dc47d5f4a4e00de))
* **platform:** address the review of the waterfall ([60ae8f9](https://github.com/juancavallotti/octo/commit/60ae8f9af1adf1a2f8e418cfb7ee661bb12ffdf6))
* **platform:** complete the MemoryThread fixture ([0790dbf](https://github.com/juancavallotti/octo/commit/0790dbff863daf7221e783b34710b021291b418e))
* **platform:** keep Tab going forwards, and the app name legible ([a244f56](https://github.com/juancavallotti/octo/commit/a244f56c2a11a57d40c4167f8051f04a7dc7580d))
* **platform:** stop a conversation row overflowing its card ([16f2417](https://github.com/juancavallotti/octo/commit/16f24178d927a35f5089847c26de67bef0b9975f))
* **services/api:** a redirect must not hand credentials to a plaintext hop or another host ([2ca27c2](https://github.com/juancavallotti/octo/commit/2ca27c223cfbeef8635b5ee13c60052f3bcf51b7))
* **services/api:** a successful write must carry a usable version ([0ae30e1](https://github.com/juancavallotti/octo/commit/0ae30e15e9d863efbde82aed1452baaa2cf4d121))
* **services/api:** do not put platform credentials on the wire in the clear ([30c7c00](https://github.com/juancavallotti/octo/commit/30c7c00447374cd3915208cb736daef5efb90980))
* **services/api:** make Close actually stop the background work ([cc47e55](https://github.com/juancavallotti/octo/commit/cc47e55cf9cf8bd9b54129b6953e6997939df0e9))
* **services/api:** report the lease release, and stop the namespace enum contradicting itself ([0051ed5](https://github.com/juancavallotti/octo/commit/0051ed5d1d53d822048fcb0f2b5584d7a0dc8c88))
* **services/api:** report the scratch prefix the verifier wrote under ([3de8493](https://github.com/juancavallotti/octo/commit/3de84939f25dd656c47e9ca2a0e322061174eb6f))
* **services/api:** survive a blip, and stop logging on the network thread ([593a38f](https://github.com/juancavallotti/octo/commit/593a38fc935043d5c997ecf536b11195e09dbcc3))
* **services/api:** the remaining review findings ([1fe31cc](https://github.com/juancavallotti/octo/commit/1fe31cc96ac62e5dc16c5f28adf22e20c0e0f0bb))
* **util:** a match that never happened scores zero under either bias ([6b62711](https://github.com/juancavallotti/octo/commit/6b62711e43830b5f2df7592422d43536c6e05275))
* **util:** take the tightest run when a letter repeats ([d644ff2](https://github.com/juancavallotti/octo/commit/d644ff2a651e159ab43a390f65c2bb3b8e18751f))


### Refactoring

* **platform:** choose the trace window before the app it narrows ([113753c](https://github.com/juancavallotti/octo/commit/113753cc15055db726694694c8ad14e16a7fa07a))
* **platform:** pick objects and memory scope from the picker ([c15a068](https://github.com/juancavallotti/octo/commit/c15a0684c729647f7a27c0995de8742caeb3de17))
* **platform:** pick the traces app from the picker ([3a33fe9](https://github.com/juancavallotti/octo/commit/3a33fe9bc62c4956532b7a2ad6885583f8158677))


### Documentation

* correct three counts and the scale-to-zero cron claim ([674697d](https://github.com/juancavallotti/octo/commit/674697dbcfa497191d91056301d44e693dd56fe8))
* every layer owns the problem it creates ([374f523](https://github.com/juancavallotti/octo/commit/374f5234f6758d6759d4fa263f6156e3256ae9ee))
* one layering rule, and streamline the instructions that contradict each other ([cbdfbc4](https://github.com/juancavallotti/octo/commit/cbdfbc42f5474e5daccf6713e5300b72db172194))
* **platform:** what the trace chart now draws, and what a row says ([b8633a3](https://github.com/juancavallotti/octo/commit/b8633a3f4379b7153ec78ee0d97352a56b7cd76d))
* refresh the downloadable contract for the delete-version and proxy notes ([fe7d394](https://github.com/juancavallotti/octo/commit/fe7d394f5e4610375f6882269a5bb208be7c8262))
* refresh the downloadable platform API contract ([4f85275](https://github.com/juancavallotti/octo/commit/4f85275d3c843b5b10ec3ccebef49a953b5cfcf6))
* **services/api:** say what a delete's version means, and what a proxy does to a subject ([d53727a](https://github.com/juancavallotti/octo/commit/d53727aa859350b3e9c345699ecb4ffb933fe387))
* streamline the agent instructions that contradict each other ([ee4aa73](https://github.com/juancavallotti/octo/commit/ee4aa736cc94350840c950799368e01501d9be7f))
* the CLI-command facet in extension-points ([cff8ee0](https://github.com/juancavallotti/octo/commit/cff8ee06fc7b119084ef02f41ac3774cfb9d89bb))
* the contract lives in the api build, and the site copy is the front door ([c58717b](https://github.com/juancavallotti/octo/commit/c58717b6692232fd9eaa06e114e4917d195a4bc3))
* the platform API guide ([b2a8baa](https://github.com/juancavallotti/octo/commit/b2a8baad5edfa6791b147fac8d2de6e0762c5661))
* the platform API guide ([04e4f0f](https://github.com/juancavallotti/octo/commit/04e4f0fef7764b06f6eecc48910b9045f43feaa5))

## [0.8.8](https://github.com/juancavallotti/octo/compare/v0.8.7...v0.8.8) (2026-08-27)


### Features

* **agent:** Dr. Octo drops his own memory layer for the runtime's ([c8dc6a9](https://github.com/juancavallotti/octo/commit/c8dc6a920e87d59348a5143f1fe47ac22606e5a9))
* **agent:** Dr. Octo drops his own memory layer for the runtime's ([285a7e3](https://github.com/juancavallotti/octo/commit/285a7e3a0fdc9a7dcd026a9749d3f3f063977dc0)), closes [#362](https://github.com/juancavallotti/octo/issues/362)
* **deploy:** configure the embedding server from the deployment ([28b6770](https://github.com/juancavallotti/octo/commit/28b677017db0be8cfff0ba59252ef5af9f79d82a))
* **embeddings:** an embedding server, so the key lives in one pod ([18d49cf](https://github.com/juancavallotti/octo/commit/18d49cf2a83403d653d2061ff9ce6750ea94fb5c))
* **http:** add byte-oriented request primitives ([9073f44](https://github.com/juancavallotti/octo/commit/9073f44e37e61ad56c2ef5902e8cd9c564cbb1e7))
* **http:** forward a runtime credential from the rest blocks ([d0a9cb6](https://github.com/juancavallotti/octo/commit/d0a9cb63046da388d2bbc46bc6ba2f0f73f3ed50))
* **http:** let a rest block send the caller's credential ([47ac6e7](https://github.com/juancavallotti/octo/commit/47ac6e7a11061e981f91619ab54dc2a6a75331b2))
* **http:** let a rest block send the caller's credential ([9ad5c7c](https://github.com/juancavallotti/octo/commit/9ad5c7cb9dae74b0d485f77abea42eec64b8a315)), closes [#378](https://github.com/juancavallotti/octo/issues/378)
* **http:** let the rest blocks send a per-message credential ([de50ea4](https://github.com/juancavallotti/octo/commit/de50ea4eb7095f9bbb5c2008d2b714297dbf645c))
* **orchestrator:** add the integration bundle archive format ([896a743](https://github.com/juancavallotti/octo/commit/896a743033b62ff13bf4be504ba01268f5156b95))
* **orchestrator:** export, import and replace integrations as bundles ([21678dc](https://github.com/juancavallotti/octo/commit/21678dcb10e03e55bb52c9fd226310a2410e4c1c))
* **orchestrator:** import and export integrations as bundles ([d1f168a](https://github.com/juancavallotti/octo/commit/d1f168a5bc6f70e47334d5e6d714d45f68aae011))
* **orchestrator:** serve the bundle import/export routes ([5ed5eec](https://github.com/juancavallotti/octo/commit/5ed5eeced5d2c01f6337abc934ccf3658d31637a))
* **platform:** configure embeddings, and read what agents remember ([594e4f0](https://github.com/juancavallotti/octo/commit/594e4f0ef79f4f02a4b8b8fdeacbfe770513c5c3))
* **platform:** download and upload integrations and resources in the manager ([e9c3e3f](https://github.com/juancavallotti/octo/commit/e9c3e3fc8355576c9eece2a1b95c8f5a288c41f0))
* **platform:** download and upload integrations as bundles in the manager ([4bfc799](https://github.com/juancavallotti/octo/commit/4bfc799a2390c787ce5803d88ac784c902982abb))
* **platform:** reach the orchestrator's bundle routes from the BFF ([3c46dd0](https://github.com/juancavallotti/octo/commit/3c46dd0db74b7a60f281fe84f6f9349cbe9c813f))
* **platform:** show what the agent still carries, beside what it said ([5fef9cf](https://github.com/juancavallotti/octo/commit/5fef9cff24b6d00bf32d18d65363d675dd6aab71))
* **platform:** store agent memory in the orchestrator database ([9f89f68](https://github.com/juancavallotti/octo/commit/9f89f68ac4e8ee14696e6d255dbbdd69e4973b2b)), closes [#362](https://github.com/juancavallotti/octo/issues/362)
* **runtime:** first-class agent memory as a runtime service ([8118db8](https://github.com/juancavallotti/octo/commit/8118db825d667ef3363b33a299ad6535191b419e))
* **runtime:** let an agent name its own conversations ([27cc3c9](https://github.com/juancavallotti/octo/commit/27cc3c935e408e16d0a5cedfee5c502f46b47c1b))
* **standalone:** store agent memory on disk ([969a965](https://github.com/juancavallotti/octo/commit/969a965dcec592543c4626f04caff5901e70a1c8))


### Bug Fixes

* **agent:** make Dr. Octo's naming chain actually answer ([2e708b0](https://github.com/juancavallotti/octo/commit/2e708b097a80eec0d298a3932e339b9168a41c08))
* **agent:** name conversations that have a subject, and label the rest ([9b6719c](https://github.com/juancavallotti/octo/commit/9b6719c479d88246560d7e13734d379099fc0b4d))
* **agent:** name the conversation the agent actually wrote ([f81c5ce](https://github.com/juancavallotti/octo/commit/f81c5ce870da16f94de35ac673a2269acf4efe01))
* **agent:** the chat panel drops the context it caused to be there ([d0c2be1](https://github.com/juancavallotti/octo/commit/d0c2be15e31e264dc714a478f77dd1c6973d4998))
* **http:** guard the forwarded credential before trimming it ([dc43245](https://github.com/juancavallotti/octo/commit/dc43245410e1acd49ae77fda84912aa33b5af822))
* **k8s:** clear the linter on the memory client ([1903363](https://github.com/juancavallotti/octo/commit/19033635bc19beb1e88441faa91ba1b7291a6d5a))
* **orchestrator:** keep exclusions excluding in the OR'd search ([2304e6a](https://github.com/juancavallotti/octo/commit/2304e6a99cdf4d12bc24ab3cc580e127f4317f71))
* **orchestrator:** keep exclusions excluding, whichever side they are on ([8d41697](https://github.com/juancavallotti/octo/commit/8d416975c6546d1e1c9cb54b0171f3e3bd45a14d))
* **orchestrator:** OR the terms in the fallback search ([b1acfa2](https://github.com/juancavallotti/octo/commit/b1acfa225d7b7b1ed1545bd70894c0d6658c1253))
* **orchestrator:** refuse a stale write to erased memory, and sweep atomically ([6c308df](https://github.com/juancavallotti/octo/commit/6c308df7834f810a4fd9420a0f7ffb7415a8de90))
* **platform:** keep one embedding space, and one selection, at a time ([7e370cd](https://github.com/juancavallotti/octo/commit/7e370cdec2505f64287787a0b5740394edeb8a49))
* **platform:** record who a conversation is with ([4905dd9](https://github.com/juancavallotti/octo/commit/4905dd92b1d3c1fba71e14f02b6d4f6f4ad9d564))
* **platform:** resuming a conversation continues it, rather than forking one ([b8c850e](https://github.com/juancavallotti/octo/commit/b8c850e9b4281f2c69c781e7e65f522365e63acd))
* **runtime:** act on CodeRabbit's review of the memory seam ([1b9216c](https://github.com/juancavallotti/octo/commit/1b9216cbc443b2fb13637eb20748955c85cc6d01))
* **runtime:** bound the memory preamble and stop it evading the context budget ([9fe3a0e](https://github.com/juancavallotti/octo/commit/9fe3a0e464ebc644089edbefa3b51ca21ad2023c))
* **runtime:** clear the linter on the memory seam ([cd993bd](https://github.com/juancavallotti/octo/commit/cd993bd7c0a0fe90377a768b62166ab91ab12f4d))
* **standalone:** clear the linter on the disk store ([c75e4fb](https://github.com/juancavallotti/octo/commit/c75e4fb607ce2ee6bd5035dd1177a107a503cc94))
* **standalone:** search every conversation, and end a listing on a stale cursor ([918ca31](https://github.com/juancavallotti/octo/commit/918ca31ca2d3fe855cb902bb7279218787b36671))


### Refactoring

* **agent:** Dr. Octo names conversations through the slot, not a queue ([94ba940](https://github.com/juancavallotti/octo/commit/94ba9402fd2194cf581c79405e9b28516ebbca32))
* **agent:** the specialists become flows, so they can be tested ([4fe8548](https://github.com/juancavallotti/octo/commit/4fe8548c69052202881124c6ab8d1e85c5480a7d))
* **orchestrator:** reach the embedding server, hold no provider code ([d72229f](https://github.com/juancavallotti/octo/commit/d72229ffb77c89a44d629d89d837ec94c2a6afa2))
* **platform:** lift the memory viewer's state into a hook ([ad0f63b](https://github.com/juancavallotti/octo/commit/ad0f63bb2569647f8970414379f0821ea38795de))
* **platform:** one page for the platform agent, and memory where it belongs ([cbe58bf](https://github.com/juancavallotti/octo/commit/cbe58bfe10020bbae1ba954e2ea7c5eab9badb71))
* **platform:** the embedding report moves to the page that searches ([039d598](https://github.com/juancavallotti/octo/commit/039d598e874d48d9069e5852459852b6a82d074b))
* **platform:** the memory viewer gets the width, and three tabs ([6b06bfd](https://github.com/juancavallotti/octo/commit/6b06bfd5e8c6e3d9a8d0e50dd99a958ae1e4cc02))


### Documentation

* **agent:** describe the memory he actually has ([1b89adb](https://github.com/juancavallotti/octo/commit/1b89adb716e58e59ee3606eef648d6bb281daf26))
* **ai:** correct the naming example, which did not work ([15ffb5f](https://github.com/juancavallotti/octo/commit/15ffb5f6180f66b6551590596ed47789eafaa5ea))
* **ai:** say that history keeps the opening turn verbatim ([c1754f8](https://github.com/juancavallotti/octo/commit/c1754f8c131206ed85b411b8b47ebac87a072d3b))
* **platform:** describe the naming that exists, not the one that did ([de6a7f1](https://github.com/juancavallotti/octo/commit/de6a7f143fbb2f08c93d2f5c62662fdef11d7487))
* **platform:** move embeddings off the agent page here too ([84e45d5](https://github.com/juancavallotti/octo/commit/84e45d52d666466fb7cbe8f40e927f5d7892a167))
* **platform:** say that working memory carries the tool traffic ([21d2785](https://github.com/juancavallotti/octo/commit/21d2785dd65ab43a333c48db0c1014e06e103f4f))

## [0.8.7](https://github.com/juancavallotti/octo/compare/v0.8.6...v0.8.7) (2026-08-24)


### Features

* **agent:** give each specialist its own conversation ([6143846](https://github.com/juancavallotti/octo/commit/61438465e266535df0fdf58d9d42dc9f1f1840f0))
* **agent:** split Dr. Octo into a coordinator and two specialists ([cba88a8](https://github.com/juancavallotti/octo/commit/cba88a8419072eb5aec5516c763e086d40f622dc))
* **agent:** split Dr. Octo into a coordinator and two specialists ([835f172](https://github.com/juancavallotti/octo/commit/835f17284aabca3fbc92cbda242290a1499f6935))
* **deploy:** let a Cloud Build deploy set the sign-in button's provider name ([0573039](https://github.com/juancavallotti/octo/commit/0573039d7c683388d9f09d6903e40d44fb3095d9))
* **deploy:** let a Cloud Build deploy set the sign-in button's provider name ([31944e3](https://github.com/juancavallotti/octo/commit/31944e3f15423efbfbae927d917bed9f891d58c0))
* **engine:** tell a tool branch about its call, and let memory be volatile ([417a65e](https://github.com/juancavallotti/octo/commit/417a65efee919b87c1918a346f7e1b4b8f3b8ff7))
* **expr:** add uuid() to the expression language ([3c3f158](https://github.com/juancavallotti/octo/commit/3c3f158b15308377ab485f721c28cd9a98341bb5))
* **expr:** add uuid() to the expression language ([a906f2f](https://github.com/juancavallotti/octo/commit/a906f2f79316f43f33ee3683da1fcb0b8948a5ae))


### Bug Fixes

* **engine:** report two agents sharing one conversation ([78e76fe](https://github.com/juancavallotti/octo/commit/78e76feb05e3458c4f018b44c97e484649ce8e60))
* **platform:** keep the agent panel visible when a newer bundle ships ([3be04ea](https://github.com/juancavallotti/octo/commit/3be04ea7bf7b00001043e38bd853d1f21ae09058))
* **platform:** keep the agent panel when a newer bundle ships ([ae00742](https://github.com/juancavallotti/octo/commit/ae007427c01d264213e746d1e4cba320062e0e68))
* **platform:** three test fixtures that never type-checked ([81e1f55](https://github.com/juancavallotti/octo/commit/81e1f557d863ae33a75d7f409cb4567f514230b0))
* **runtime:** start the memory save clock at the save, not at the run ([4e280e2](https://github.com/juancavallotti/octo/commit/4e280e2023ee90914a8695c4fb593daa15f65db1))


### Refactoring

* **runtime:** mint CEL uuid() from the standard library ([c486856](https://github.com/juancavallotti/octo/commit/c4868566db14a19e3c88987f90c157ea7e5e6698))
* **runtime:** mint CEL uuid() from the standard library ([b3b4703](https://github.com/juancavallotti/octo/commit/b3b4703e0c0eb9dddb0c0359b87fbe71ec3a3744)), closes [#368](https://github.com/juancavallotti/octo/issues/368)


### Documentation

* **agent:** escape what goes into a report, and keep its tables readable ([0798d14](https://github.com/juancavallotti/octo/commit/0798d1499872f3bfd49b28b63d1cdf2d90fd226d))

## [0.8.6](https://github.com/juancavallotti/octo/compare/v0.8.5...v0.8.6) (2026-08-23)


### Features

* **agent:** give Dr. Octo 60 turns, an admin control for it, and a clearer persona ([bbd0cc0](https://github.com/juancavallotti/octo/commit/bbd0cc038cbb9514d4ecb79ee3e9ed9bff193ab1))
* **deploy:** emit the generic OIDC env from the chart and Terraform ([e8fcda9](https://github.com/juancavallotti/octo/commit/e8fcda94184e9ba1de3e415a4999fc526960d387))
* **helm:** bundle Redis, and report what this installation can reach ([69864a7](https://github.com/juancavallotti/octo/commit/69864a7a42ac59b81129c5bcc8dfbca5fa078ae6))
* **logs:** fold a streaming block's per-frame trace records into one row ([7e4ff8c](https://github.com/juancavallotti/octo/commit/7e4ff8cf9bb327050f719678563bc3f857a188dc))
* **logs:** fold a streaming block's per-frame trace records into one row ([67ecf89](https://github.com/juancavallotti/octo/commit/67ecf89f745b65b52c9eebae64d4d4f10caca70a))
* **orchestrator:** reconcile deployments, agent settings and secrets with the cluster ([7b97238](https://github.com/juancavallotti/octo/commit/7b97238e4677191a0905b356cdeaeefe26af4f14))
* **orchestrator:** reconcile deployments, secrets and the agent against the cluster ([eeaf9a1](https://github.com/juancavallotti/octo/commit/eeaf9a1aae28ce08e094c4f8a0f8acadd3cac09c))
* **platform:** back the volatile KV tier with Redis, and report on both stores ([01c685a](https://github.com/juancavallotti/octo/commit/01c685ad898f9e2266c418001156f5ccde7be94c))
* **platform:** back the volatile KV tier with Redis, and report on both stores ([1058b3f](https://github.com/juancavallotti/octo/commit/1058b3f754a0164a18e8d0e60c9e8e52537ee5da))
* **platform:** grow the agent composer with the draft, up to four lines ([90f85b4](https://github.com/juancavallotti/octo/commit/90f85b4e5e747dec371b385d68a9ee03f3b17873))
* **platform:** name the sign-in provider from configuration ([5122b04](https://github.com/juancavallotti/octo/commit/5122b04ff1bf02cba3b7c8b636cdde2e1325766f))
* **platform:** serve a real page when a request reaches no integration ([700f181](https://github.com/juancavallotti/octo/commit/700f1815c6583209ffa325edc5fa0f506195faf3))
* **platform:** serve a real page when a request reaches no integration ([1749d21](https://github.com/juancavallotti/octo/commit/1749d2150ce71ecaa661896ecc1507e98ec64324))
* **runtime:** let objects choose a durability tier, and put the cache in the volatile one ([b465830](https://github.com/juancavallotti/octo/commit/b465830e339d852cbc7ba60049f92e451940fe5b))
* **runtime:** serialize the standalone object store to disk ([5df04b8](https://github.com/juancavallotti/octo/commit/5df04b878e9e3abb50eb083c4dcd5a7081be0c9f))
* support any OIDC provider, not just one ([0f7cc04](https://github.com/juancavallotti/octo/commit/0f7cc04ae52ce1c4928c9ae55788efcb78a6fb07))


### Bug Fixes

* **agent:** name a conversation with a connector that does not reason ([eb8730e](https://github.com/juancavallotti/octo/commit/eb8730e231b1fcf4fddf5d990c329b94a0d183a2))
* **agent:** name a conversation with a connector that does not reason ([b21f01c](https://github.com/juancavallotti/octo/commit/b21f01c00505fdccf76c6a2e82f46bdf0f18f701))
* **agent:** restore the scrollHeight stub, and state the turn-limit range ([75024a0](https://github.com/juancavallotti/octo/commit/75024a0aa189a3c6b513ea4635d47396e2b746b9))
* **helm:** keep an external Redis password out of the workload, and report a Redis that is down ([3609a03](https://github.com/juancavallotti/octo/commit/3609a03574047ab48c001e0f7e15b8961b86b3ea))
* **logs:** sweep finished folds on a timer of their own ([37fec74](https://github.com/juancavallotti/octo/commit/37fec74b1879578f18ba15bf8956a13cc7109560))
* **orchestrator:** never delete on the strength of an absent listing alone ([564dad5](https://github.com/juancavallotti/octo/commit/564dad54a3ca8887015875c051e554bfe22b144b))
* **orchestrator:** resolve a secret's existence and its keys in one read ([f93d387](https://github.com/juancavallotti/octo/commit/f93d3877c3af95c16b46e738fb816840c43e8c40))
* **platform:** answer a webhook with JSON, not a 12 KB error page ([a1a3fa3](https://github.com/juancavallotti/octo/commit/a1a3fa38a8b81081a8f5de6b9c16bc39c9834d14))
* **platform:** answer a webhook with JSON, not a 12 KB error page ([dda913e](https://github.com/juancavallotti/octo/commit/dda913ea2eba0c06963f2db58e03ee6bc7953a5a))


### Refactoring

* **platform:** read OIDC config from provider-neutral vars ([cf69045](https://github.com/juancavallotti/octo/commit/cf6904553709ddc1ef118c465f73e56759550ae3))


### Documentation

* **deploy:** the images require BuildKit, and why ([2edcd5d](https://github.com/juancavallotti/octo/commit/2edcd5dc46b0177b4ad6358baa253f513003929b))
* document the generic OIDC surface, and what MCP asks of a provider ([aea562f](https://github.com/juancavallotti/octo/commit/aea562ffec3a1ca42490be3c0c19cc5bf32e68bc))

## [0.8.5](https://github.com/juancavallotti/octo/compare/v0.8.4...v0.8.5) (2026-08-23)


### Features

* **cel:** decode and build multipart bodies ([f8fb362](https://github.com/juancavallotti/octo/commit/f8fb362e42f5f49823e3972f18b19fccf53ac93d))
* **httpclient:** authenticate to GCP with the metadata server ([201caf4](https://github.com/juancavallotti/octo/commit/201caf49ba091765e8dce4a9fc6a3b1a4444b852))
* **httpclient:** authenticate with the GCP metadata server ([48706f2](https://github.com/juancavallotti/octo/commit/48706f2eed9aa24b9a231dd3a1d7ffb9f56f4797))
* **httpclient:** send multipart bodies from the rest block ([5f1c84c](https://github.com/juancavallotti/octo/commit/5f1c84c784d6e395921a31848ce4c00f8e0f32d3))
* **http:** decode multipart requests in the http source ([b418280](https://github.com/juancavallotti/octo/commit/b41828049233e6d668442350a0cde5cc5f4a5104))
* **types:** carry decoded multipart parts on a raw body ([9e2f3e1](https://github.com/juancavallotti/octo/commit/9e2f3e18cb35192cc35a3e55bc39b1fb68ac65b6))


### Documentation

* **cel:** document the multipart functions ([2aedc83](https://github.com/juancavallotti/octo/commit/2aedc8370550f58a9b0e7f36259a87cdafccf3a2))
* **deploy:** where the binaries in an image come from ([4e5aee1](https://github.com/juancavallotti/octo/commit/4e5aee16b6584f4d0ec701d904425b00ea378ce8))
* **httpclient:** document GCP metadata auth, and teach both features to the agent ([cad49c1](https://github.com/juancavallotti/octo/commit/cad49c1abd178de503d9a0ad5f205154e67a029c))
* **http:** document multipart on the source and the rest block ([8866f82](https://github.com/juancavallotti/octo/commit/8866f823e9424f8ec9bc8aae277a585f149c8c6c))

## [0.8.4](https://github.com/juancavallotti/octo/compare/v0.8.3...v0.8.4) (2026-08-22)


### Features

* **agent:** Dr. Octo can be stopped, steered, and returned to ([6a03470](https://github.com/juancavallotti/octo/commit/6a03470ec3b16ee610f98451bf9efbc59a3b89d8))
* **agent:** Dr. Octo can be stopped, steered, and returned to ([7ca7d6b](https://github.com/juancavallotti/octo/commit/7ca7d6b7e853169b6864bef5438e09cefd28fc1e))
* **connectors:** add an llm-openrouter connector ([b58b509](https://github.com/juancavallotti/octo/commit/b58b5098accdabdf72f6fcf94a47bc837ae0cad8))
* **core:** a lease a caller can fail to take ([4822226](https://github.com/juancavallotti/octo/commit/482222660c936f1ee5205e09f4f8340d9df84d40))
* **core:** a lease a caller can fail to take ([f992d53](https://github.com/juancavallotti/octo/commit/f992d538c3b1c79e276de7c8453b00892ae60478))
* **core:** carry a provider-reported call cost on llm usage ([1de97e8](https://github.com/juancavallotti/octo/commit/1de97e87f9828210d04196b241ad7664523009b8))
* **core:** every module carries leases ([93d8f58](https://github.com/juancavallotti/octo/commit/93d8f58af1ddef454651f50b33fb731894ff2710))
* **core:** report the tokens a provider actually read ([6c66a54](https://github.com/juancavallotti/octo/commit/6c66a5433ef4cbf66882caae77b0faf2d3906c45))
* **engine:** budget an agent's whole context from measured usage ([c1b149d](https://github.com/juancavallotti/octo/commit/c1b149d4f5be756fe0f382db1367c691c6b7edf4))
* **engine:** calibrate transcript sizes against the measured prompt ([4b9dfde](https://github.com/juancavallotti/octo/commit/4b9dfde2a809726739ebac82fb636ee563c3d4d9))
* **engine:** claim an agent run across the cluster ([06a1172](https://github.com/juancavallotti/octo/commit/06a1172aa429fdf12246bab2ce6eb7e5343e89bd))
* **engine:** claim an agent run across the cluster ([d5de50c](https://github.com/juancavallotti/octo/commit/d5de50c3d07dea17191045d02454bad0db63d9b5))
* **engine:** let a later message join or stop a run in flight ([58e3e44](https://github.com/juancavallotti/octo/commit/58e3e443755ffcb51720a8258dcfff9db4ceddb6))
* **engine:** let a later message join or stop an agent run in flight ([86bdec8](https://github.com/juancavallotti/octo/commit/86bdec8d1a9a2c4ab64afbae2e3e73731fb90988))
* **engine:** measure an agent's context instead of guessing it ([4509138](https://github.com/juancavallotti/octo/commit/45091389d128c357cf6e50126c08cdb710f8cd66))
* **engine:** report what compaction did, and how full the context is ([c60f6dc](https://github.com/juancavallotti/octo/commit/c60f6dc15b9f73e1ec9d90de4a7a7f6117144a43))
* **http:** let a route say which methods it answers ([02dfa62](https://github.com/juancavallotti/octo/commit/02dfa625424d9bfe1b6a887abcaa74e71bd2146d))
* **logs:** price from an ordered list of rate cards ([8e1acac](https://github.com/juancavallotti/octo/commit/8e1acace4756ea790044f4e3f23ae1460680f545))
* **logs:** read model prices from openrouter's catalogue ([2c8de63](https://github.com/juancavallotti/octo/commit/2c8de63d7cea08c1ca758c26dcf53b2e721d8993))
* **logs:** store the cost a provider reports for a call ([a3be7f0](https://github.com/juancavallotti/octo/commit/a3be7f0288d1a9d68c915ae0b9fc4f618855ad06))
* **orchestrator:** accept openrouter as a site llm provider ([dec0a6b](https://github.com/juancavallotti/octo/commit/dec0a6be9dc917e596cbffde29eeea33281810b2))
* **platform:** a drawer that shows what Dr. Octo is doing ([08a6689](https://github.com/juancavallotti/octo/commit/08a668914a8e45aa71ed95624f3688a4a2443206))
* **platform:** a drawer you can read, and a scroll that lets you ([d273008](https://github.com/juancavallotti/octo/commit/d27300868526a71f95c81b7474b587723eeb774a))
* **platform:** a message he reads takes its place in the conversation ([61acecb](https://github.com/juancavallotti/octo/commit/61acecb046b9e8020904df01fd34e6a63a01963b))
* **platform:** offer openrouter in the admin llm form ([0b1701c](https://github.com/juancavallotti/octo/commit/0b1701cec306e0d5551c8b3d86eea2886c858940))
* **platform:** read a person's past conversations with Dr. Octo ([fe869be](https://github.com/juancavallotti/octo/commit/fe869be56916d9ea6284fb5f80fdc7baf2b6dfda))
* **platform:** read the four frames the panel was throwing away ([153939f](https://github.com/juancavallotti/octo/commit/153939fd851400300af5c619172d2f5e3aea4286))
* **platform:** say what became of a message sent mid-answer ([af030c1](https://github.com/juancavallotti/octo/commit/af030c103a1c2d1fcd850bc122b65f0d2104efcd))
* **platform:** show agent compaction in the trace waterfall ([325b658](https://github.com/juancavallotti/octo/commit/325b6586fd3c457cced53e4cdb711961e859fbfb))
* **platform:** show the input/output token split on a trace ([464ee7c](https://github.com/juancavallotti/octo/commit/464ee7c3ace2b899f4eecb9253c4e81eae544fc6))
* **platform:** show the token split, and report what calls actually cost ([caf08ac](https://github.com/juancavallotti/octo/commit/caf08acdd94890d8ced5caab3aab18910b7c0d3c))
* **platform:** Stop says so, rather than only hanging up ([b22f0bd](https://github.com/juancavallotti/octo/commit/b22f0bd1b3671836d7f61d3f9cc454a260528b8c))
* **platform:** type while he works, and come back to what was said ([abd41e4](https://github.com/juancavallotti/octo/commit/abd41e43013a09e5c92e98e874ab3c7f25bf801f))
* **runtime:** ship the openrouter connector in the octo binary ([49f8f60](https://github.com/juancavallotti/octo/commit/49f8f60685c92e37685e158479d84a993d90758e))
* **services:** a fail-fast lease on a Kubernetes Lease object ([4934f23](https://github.com/juancavallotti/octo/commit/4934f23419c1cdde5cb68181e3ab13610ae618e9))
* **services:** an in-process lease for the standalone module ([3d02ba6](https://github.com/juancavallotti/octo/commit/3d02ba6b8f2ec07f4f7b430dc12b9fe986cb8129))


### Bug Fixes

* **agent:** a follow-up does not repeat what the run already knows ([dcdc062](https://github.com/juancavallotti/octo/commit/dcdc0625ce8c650d9dd23038d9db00d205a6732c))
* **agent:** a name that could not be written must not cost the record ([5cd5058](https://github.com/juancavallotti/octo/commit/5cd5058ba1d42a024d4851b06dc7ad1b3af04e36))
* **connectors:** give llm-openrouter the embeddings it actually has ([7edf767](https://github.com/juancavallotti/octo/commit/7edf7670e005761296fca632e36f6cb02109c51d))
* **engine:** a compaction that finds nothing must still say it finished ([9070d17](https://github.com/juancavallotti/octo/commit/9070d17dcba300a19a365065d854f6f9a61ffa52))
* **engine:** bound how long a run may hold its conversation ([19d20e0](https://github.com/juancavallotti/octo/commit/19d20e0455f28b8ea6e04be445c264014555538b))
* **engine:** do not let an empty message evict a live run ([3591bbb](https://github.com/juancavallotti/octo/commit/3591bbbc96510c7eb744eda2265591cafe0ae26e))
* **engine:** let the context meter take a negative residual ([038a784](https://github.com/juancavallotti/octo/commit/038a7849a9d65ad21b2c5376acced5427260778e))
* **engine:** say so when a run never answered what it accepted ([72f8048](https://github.com/juancavallotti/octo/commit/72f80482b5aa155b2c4b7e6348679ae2a9ff3913))
* **engine:** scope a run's claim to the block that made it ([f272953](https://github.com/juancavallotti/octo/commit/f27295382730e39925411c8a66f442e163b28799))
* **logs:** refuse a catalogue price that is not a price ([2a963b5](https://github.com/juancavallotti/octo/commit/2a963b5aa3452349d3f84ea5d8a18f73aa6b1323))
* **platform:** a request body that is not an object is a bad request ([1908927](https://github.com/juancavallotti/octo/commit/190892788cb019321161f1458ddbbeecdf4fbcee))
* **platform:** pick a unit from the figure that will be shown ([0970076](https://github.com/juancavallotti/octo/commit/097007644e839771e251bc83d0fcf81648233fee))
* **platform:** the reasoning box was scrolling the whole transcript ([131e324](https://github.com/juancavallotti/octo/commit/131e3246b5118acd3b6ffa47633a8b0d6fb3501c))
* **platform:** the status strip lost the run when you typed at it ([9bf9324](https://github.com/juancavallotti/octo/commit/9bf9324450a6ccaa7ec6bf67a8309a9bf8b9deda))
* **services:** a sub-second lease was expired the moment it was written ([2238938](https://github.com/juancavallotti/octo/commit/2238938d691f1bf3c660ad9ed7303a17bbfe6d62))


### Refactoring

* **engine:** claim a run on the conversation it already has ([bc1b5e3](https://github.com/juancavallotti/octo/commit/bc1b5e3f1ecc07b7d04bc0de9c22a3a857456212))
* **engine:** store agent memory in an envelope with its size ([02d117a](https://github.com/juancavallotti/octo/commit/02d117a65f750ac05c10a05bab5f6312bf619d9b))
* **platform:** a turn is an ordered log, not three buckets ([b8297c4](https://github.com/juancavallotti/octo/commit/b8297c463d95d0dadb8aa30ff4bd835e7843b950))


### Documentation

* a lease is not an election ([2199379](https://github.com/juancavallotti/octo/commit/21993796906ffa08a958f8fe2c09ac7877e68b5c))
* **ai:** document steering a running agent ([fb78b4c](https://github.com/juancavallotti/octo/commit/fb78b4c4adc945b2cb5dc2a2f1b06bfa32cbe61c))
* **ai:** the claim is cluster-wide now ([28896cf](https://github.com/juancavallotti/octo/commit/28896cf8dd888e404b301c11d6796a7822a1b4fb))
* **connectors:** document the openrouter llm provider ([a043139](https://github.com/juancavallotti/octo/commit/a043139f08c3ce1801438a5d269da09d11e9420e))
* **platform:** document the openrouter engine option ([32b8674](https://github.com/juancavallotti/octo/commit/32b8674e2d76cf2fd8234b496d8f725056667cdf))
* **platform:** Dr. Octo keeps a record you can come back to ([bb4f111](https://github.com/juancavallotti/octo/commit/bb4f1116edadf59e64fc173fe9702cd77b45a172))
* **platform:** what the drawer shows, and what a replay is ([2cac385](https://github.com/juancavallotti/octo/commit/2cac3855e3dc9bfc743add544e57aa23cb0d9221))
* **platform:** what the reasoning panel does while he is working ([95cdad5](https://github.com/juancavallotti/octo/commit/95cdad5b2b213e648045e1ce7e21b6aac8ca1269))
* say why the guardrail runs on the flow's context ([111289b](https://github.com/juancavallotti/octo/commit/111289b44e7689d96446185e4ac7aa4546d1595b))
* think through distributed agent runs before building for them ([6140d61](https://github.com/juancavallotti/octo/commit/6140d61455da6b137994df64be995d5beb78bdea))

## [0.8.3](https://github.com/juancavallotti/octo/compare/v0.8.2...v0.8.3) (2026-08-16)


### Features

* **agent:** give dr. octo a workspace, commands and an http tool ([6025c42](https://github.com/juancavallotti/octo/commit/6025c42957ec1d299169ecdfa0e83c87fb494d5e))
* **agent:** install dr. octo on the agentic runner ([822eb8d](https://github.com/juancavallotti/octo/commit/822eb8db52cf20f0086f7666911903ab67dbe98e))
* an agentic runner image, and Dr. Octo on it ([2cc22d2](https://github.com/juancavallotti/octo/commit/2cc22d2f4649f26f739db32e473c52ee5f99adb0))
* **connectors:** add a file connector with file-read and file-write ([c1e6d69](https://github.com/juancavallotti/octo/commit/c1e6d69fec1e9eece2e001adab34e05e53ca2048))
* **deployments:** let a deployment request the agentic runner ([b9ae7c6](https://github.com/juancavallotti/octo/commit/b9ae7c61715d766a2f014343d378bb3cd7609b4b))
* **expr:** add fromYaml, toYaml, fromEnv and toEnv CEL functions ([a862cab](https://github.com/juancavallotti/octo/commit/a862cabee98b78881ca65188cd904989261746cd))
* **helm:** configure the agentic runner image and its workspace ([cd0ed6c](https://github.com/juancavallotti/octo/commit/cd0ed6cd1a29a5d1cb44d79be8e2399159144850))
* **orchestrator:** select a runner image per deployment ([28b9403](https://github.com/juancavallotti/octo/commit/28b9403b8306ad573ba7731e60dfebe8d162cdd1))
* **platform:** let the deploy form pick a runner ([cb5d6e0](https://github.com/juancavallotti/octo/commit/cb5d6e074cdef7184ddecffe880fb484a9e57148))
* **runtime:** add an agentic runner image ([f5c9dbc](https://github.com/juancavallotti/octo/commit/f5c9dbca606c31552ebaab9381d6ccc608725753))


### Bug Fixes

* address the coderabbit review ([8a12066](https://github.com/juancavallotti/octo/commit/8a1206698ef6c2cb85096aad739f0aa4ad031133))
* address the coderabbit review on the PR ([7d874c6](https://github.com/juancavallotti/octo/commit/7d874c64fae7bd6b4593e56182e1229084f5d904))
* **agent:** make the installer survive its own record going stale ([bc9947a](https://github.com/juancavallotti/octo/commit/bc9947a3136ec32e9fb4cc014cb9ce09cfb4c025))
* **agent:** teach dr. octo the mock schema the runner actually accepts ([071441d](https://github.com/juancavallotti/octo/commit/071441d06c14d1ce93ee333e8a789405ad912b8e))
* **deployments:** let a rollout state the runner instead of inheriting it ([4bb2e5c](https://github.com/juancavallotti/octo/commit/4bb2e5c3f286e9130119c1be559b493819fac4d2))
* **dotenv:** quote values Parse would trim as Unicode whitespace ([3cf0ce8](https://github.com/juancavallotti/octo/commit/3cf0ce8796f8c7018e6713be655a1392c419e968))
* **dotenv:** stop a formatted value from injecting an assignment ([bb63aaf](https://github.com/juancavallotti/octo/commit/bb63aaf4fd6d8e0b93e9fdc27fa82784bf8332dc))
* **platform:** classify the file blocks as io work ([b7edeb0](https://github.com/juancavallotti/octo/commit/b7edeb0a3589c583387298c04c6c48f57c695836))
* **types:** leave raw-content mode when the body is replaced ([44a35c2](https://github.com/juancavallotti/octo/commit/44a35c22dc917a34e6d2d99dfa761e1631ea42bb))
* **types:** leave raw-content mode when the body is replaced ([26bd8b9](https://github.com/juancavallotti/octo/commit/26bd8b9c059f069cfad6d1371cfe78d9df8fa4af))


### Documentation

* **agent:** teach the skills about the file connector and its blocks ([423cc3a](https://github.com/juancavallotti/octo/commit/423cc3a5603b7c519c44fab3d027468d1be4629a))
* **cel:** note the number precision and env writing limits ([36312bd](https://github.com/juancavallotti/octo/commit/36312bd296ed971816c74e34c09c599f50c229ef))
* **cel:** sync the CEL catalogues with the runtime ([2765560](https://github.com/juancavallotti/octo/commit/2765560c19e0a79a799a53fb8524c779536a8c04))
* **concepts:** list file-read among the raw-content producers ([f37b637](https://github.com/juancavallotti/octo/commit/f37b637885ea69531fbaebf552e3bf61e93e33d0))
* **connectors:** document the file connector ([b3d1c1c](https://github.com/juancavallotti/octo/commit/b3d1c1cd1cfa7a6b81eeb84c755481025531b476))
* document the agentic runner ([8fe25f2](https://github.com/juancavallotti/octo/commit/8fe25f240a0988e0b0e8b7a4d8162cf62195da1e))
* **samples:** add a text-formats sample ([e10ee2c](https://github.com/juancavallotti/octo/commit/e10ee2c30ef512a49f5a11c9adddfe5d11cacde4))
* **samples:** add the file-io sample and its guide ([528a3b5](https://github.com/juancavallotti/octo/commit/528a3b5e0761c22e0887464d5715190ec731f908))

## [0.8.2](https://github.com/juancavallotti/octo/compare/v0.8.1...v0.8.2) (2026-08-15)


### Features

* **cel:** add hmac, hex, and constant-time compare functions ([6818839](https://github.com/juancavallotti/octo/commit/6818839de164f802730723b8c06b9a7c4d72d124))
* **engine:** add a cli-run block that runs a local program ([0298e5b](https://github.com/juancavallotti/octo/commit/0298e5bb4a0ab326eebae89e230f2aa971bc1c9b))
* **engine:** resolve cli-run programs through $PATH and make allow optional ([b5ab18c](https://github.com/juancavallotti/octo/commit/b5ab18ce08765fb88d558f7c84885f0befae09bb))
* MCP protocol gaps, webhook-signature CEL functions, and a cli-run block ([5a9c838](https://github.com/juancavallotti/octo/commit/5a9c83848f30cdb623d9709b08dc9d326fa459ed))
* **mcp:** advertise tool titles, annotations, and output schemas ([8bddc43](https://github.com/juancavallotti/octo/commit/8bddc43e52eb254da192e4d7ceeb7aa32c7efd9e))
* **mcp:** negotiate the protocol version and advertise honest capabilities ([bc51ec6](https://github.com/juancavallotti/octo/commit/bc51ec6716e9bd66ada4819c6242ada3a02f4adf))
* **mcp:** serve resources/templates/list and templated resource reads ([17c25ca](https://github.com/juancavallotti/octo/commit/17c25ca6074955a6756e3dbda18242dfa2a309c6))
* **platform:** add a Running apps bucket to the folder tree ([e7daf9e](https://github.com/juancavallotti/octo/commit/e7daf9e56c365cae153853662a42b4383624fd7c))
* **platform:** add rollout and pod logs to the deployments page ([b4c5503](https://github.com/juancavallotti/octo/commit/b4c5503beda72a4fa50eed6410294da077077c34))
* **platform:** put icons on the queue stat cards ([7771e2f](https://github.com/juancavallotti/octo/commit/7771e2f9d79b06ef4b7a60cc034ccae923d17123))


### Bug Fixes

* **editor:** register the Terminal icon so cli-run is not a generic box ([6489546](https://github.com/juancavallotti/octo/commit/648954610e7409890713ccdc3de5c8082c780217))
* **engine:** a cli-run events path observes the output, it does not eat it ([94b9991](https://github.com/juancavallotti/octo/commit/94b99918e19ab0bb447dc3530818e3b9b6e063e4))
* **engine:** a hung-up caller actually stops the command, and 14 review fixes ([761ebd5](https://github.com/juancavallotti/octo/commit/761ebd52759ff0d62cd63564a266984ec6be6532))
* **engine:** fail at build for a program the allow list can never permit ([af0d02a](https://github.com/juancavallotti/octo/commit/af0d02a4efc8460916577a85a6e8898fcfe6dceb))
* **orchestrator:** tag the agent install with the platform version ([74af7d2](https://github.com/juancavallotti/octo/commit/74af7d24befa48ad63d317a59a7a442e80c7bfee))
* **platform:** a batch of PaaS UX fixes across deployments, folders and queues ([5d45515](https://github.com/juancavallotti/octo/commit/5d4551591af6c35db1cd58423379e1605d92b5ce))
* **platform:** give a deployment card's tag and tracing pills their own row ([05fe0c3](https://github.com/juancavallotti/octo/commit/05fe0c3461b196020a010b3669ad92866c90c8d4))
* **platform:** give each queue counter one place on the page ([cec2ea7](https://github.com/juancavallotti/octo/commit/cec2ea75df727b3923759f4947aaa322ca65e1e4))
* **platform:** ignore rollout tags that arrive after the dialog moved on ([ae880cb](https://github.com/juancavallotti/octo/commit/ae880cb23578a5aa76c9501b51d9ff8021a1f0fc))
* **platform:** stop attributing connection-wide NATS counters to a subject ([20c8d97](https://github.com/juancavallotti/octo/commit/20c8d97f485fce37633685ea867c1a9d688643b6))
* **terraform:** the release plans with a digest-pinned values file ([066b7b8](https://github.com/juancavallotti/octo/commit/066b7b8a97da13b32440aebb503b58bf967d8b13))
* **terraform:** the release plans with a digest-pinned values file ([ced8d1c](https://github.com/juancavallotti/octo/commit/ced8d1c46d1eea1f928ddef6b942dadc1a8262b2))


### Refactoring

* **engine:** make the events emitter reusable beyond ai-agent ([3f706f9](https://github.com/juancavallotti/octo/commit/3f706f91ebe398953ce7f820c1726cee62fb316d))


### Documentation

* **editor:** say where the server-safe helpers live ([8f99558](https://github.com/juancavallotti/octo/commit/8f995583b781ac1d6286aa6da9fd14623cdc5a91))
* **editor:** say where the server-safe helpers live ([34bc67a](https://github.com/juancavallotti/octo/commit/34bc67a366b4c0de558b68ab9864a57d4d9d387b))
* **guides:** add guides for verifying webhooks and running commands ([931853c](https://github.com/juancavallotti/octo/commit/931853c50bfcf46b0c75411d756a2e66670773f7))

## [0.8.1](https://github.com/juancavallotti/octo/compare/v0.8.0...v0.8.1) (2026-08-12)


### Features

* **agent:** dr. octo remembers facts about the person he is talking to ([ccb7eb7](https://github.com/juancavallotti/octo/commit/ccb7eb76ee028404c96f61717bdfb6c6f032edde))
* **agent:** dr. octo speaks markdown and can move the user around ([91d7d39](https://github.com/juancavallotti/octo/commit/91d7d39842433e77f300e94b9edb970ef721f34d))
* **agent:** dr. octo, the platform agent, as an octo app ([01dbefd](https://github.com/juancavallotti/octo/commit/01dbefdf5ebfeffb65565edec806710453f3ff0c))
* **agent:** let dr. octo read stored logs and traces ([6092629](https://github.com/juancavallotti/octo/commit/60926294f33e0d2f7542c7cbe1f32ed0163e046e))
* **helm:** a nightly job that enforces the retention policy ([ce3a2cd](https://github.com/juancavallotti/octo/commit/ce3a2cd448a4f83c9ac6cf787e9282e125be1112))
* **logs:** a store for the site's retention policy ([015fed1](https://github.com/juancavallotti/octo/commit/015fed11905ebc88be52cfa9837b66e92ebfc157))
* **logs:** prune logs and traces past a cutoff ([321eca8](https://github.com/juancavallotti/octo/commit/321eca8213ec8e827b52b1c7667fe420251cdca1))
* **logs:** publish an openapi description of the api ([3acf976](https://github.com/juancavallotti/octo/commit/3acf976adcd9c2ad541bb8730db7e261a7d47965))
* **logs:** serve the retention policy and the sweep behind it ([c398cae](https://github.com/juancavallotti/octo/commit/c398cae429e964444c462be0be450fff90fbdf58))
* **orchestrator:** a store for site-wide settings ([f5ff528](https://github.com/juancavallotti/octo/commit/f5ff52849ec6262ca7c38627d51b49a1303fff56))
* **orchestrator:** describe every route the api serves ([8ddcde8](https://github.com/juancavallotti/octo/commit/8ddcde8f9150922221f74d3f9bb2dcd1c0374ae8))
* **orchestrator:** freeze the agent's edits before replacing them ([bcaee1d](https://github.com/juancavallotti/octo/commit/bcaee1d95a5a475bcf80876778e2880d5d4d3f9b))
* **orchestrator:** install dr. octo as an integration ([8b76263](https://github.com/juancavallotti/octo/commit/8b76263a3a09074d396893547c19f64fd638ad7f))
* **orchestrator:** make a settings save atomic ([e898f76](https://github.com/juancavallotti/octo/commit/e898f76235344019adc5fd451ab511f09c4bc7cb))
* **orchestrator:** per-deployment platform access grants ([049bf5c](https://github.com/juancavallotti/octo/commit/049bf5c92d7a973507b5204acbd4a45ed1062027))
* **orchestrator:** publish an openapi description of the api ([b9157b2](https://github.com/juancavallotti/octo/commit/b9157b2b9d9b4831bd1b5f55ce7d48a6588e4a1f))
* **orchestrator:** send email through the site's provider ([21ebbee](https://github.com/juancavallotti/octo/commit/21ebbee92992f23b889a7f6326122985ea9add28))
* **orchestrator:** send mail through resend ([478eaab](https://github.com/juancavallotti/octo/commit/478eaab778c96e55ee0de43e0ebff545651c3839))
* **orchestrator:** serve the site settings routes ([5b113af](https://github.com/juancavallotti/octo/commit/5b113af35502b98e4274fee13463000186242901))
* **orchestrator:** the site's email settings ([1c55fa7](https://github.com/juancavallotti/octo/commit/1c55fa7278f5eb8c201e6d3ac443a411e34ad782))
* **orchestrator:** the site's llm provider settings ([9e1bd8a](https://github.com/juancavallotti/octo/commit/9e1bd8a7fbde99f2449c1c3fd42fb63bfa099be8))
* **orchestrator:** trace the agent from his first deploy ([c68a368](https://github.com/juancavallotti/octo/commit/c68a368d4a6a05398b08fc968feb0335dfaddc42))
* **platform:** a chat panel for dr. octo on every signed-in page ([2da40b7](https://github.com/juancavallotti/octo/commit/2da40b7cacec5ad10be2ef286017a2d3312e249c))
* **platform:** a client for the site's retention policy ([75a1c5e](https://github.com/juancavallotti/octo/commit/75a1c5e9f683ee5c1a32c491147886fde98d4fac))
* **platform:** a way back to the agent this orchestrator ships ([37bc48d](https://github.com/juancavallotti/octo/commit/37bc48d6183476f590b64e730f4e30c6caf9fa02))
* **platform:** an admin page for the platform agent ([98df6a0](https://github.com/juancavallotti/octo/commit/98df6a09d57860f34f306ad3728b93ec0af888cf))
* **platform:** an admin section for site-wide settings ([6c3fd86](https://github.com/juancavallotti/octo/commit/6c3fd86a991f60e5a89d914c3ee12515ac0934f8))
* **platform:** ask for platform access in the deploy dialog ([8b4284a](https://github.com/juancavallotti/octo/commit/8b4284a12b7c81468663f7d34faa4fc798fc638a))
* **platform:** give the agent panel the same shape as an integration ([1b9a822](https://github.com/juancavallotti/octo/commit/1b9a822f5bbaa62e1e6b229b11f7eb0b4c348bc0))
* **platform:** navigation between the admin pages ([a60d40a](https://github.com/juancavallotti/octo/commit/a60d40a8ec9eb2e9d8bd5c927a91c6d9a52413cf))
* **platform:** show the thinking, open up the tool calls, and collapse instead of closing ([0082e49](https://github.com/juancavallotti/octo/commit/0082e49bc3bdf560b0b8e7bb7326c7d6e0c9a9d3))
* **platform:** stream a conversation with the agent to the browser ([ccbaac2](https://github.com/juancavallotti/octo/commit/ccbaac20ae2a9c9e730bafa9d8662c01f8db1e27))
* **platform:** the data retention admin page ([d18a3e0](https://github.com/juancavallotti/octo/commit/d18a3e0ef6095737742365bad5cdd830c4554561))
* **platform:** the data retention admin page ([27d0be5](https://github.com/juancavallotti/octo/commit/27d0be5abc533cf57dd63873699fff2705506b22))
* **runtime:** a rest block that builds the whole request from expressions ([f199073](https://github.com/juancavallotti/octo/commit/f1990730c6214ef7260f88d7ee65a39143d5afbc))
* **runtime:** a system subject convention for the platform event plane ([439ab6c](https://github.com/juancavallotti/octo/commit/439ab6c3db2128ae689e993d086a191dc1226b2f))
* **runtime:** an ai-agent states its turn and the shape of its answer ([53468af](https://github.com/juancavallotti/octo/commit/53468af1835b37a6314c1eced338788921a5ee73))
* **runtime:** openai reasons through the responses api ([0d0009a](https://github.com/juancavallotti/octo/commit/0d0009a7f9f548ae3138b63a07e6b55a68d14cca))


### Bug Fixes

* **agent:** a 404 is an out-of-date service, not a missing permission ([6d9a47a](https://github.com/juancavallotti/octo/commit/6d9a47a43937b713c49a92c59b5d40c84ebf4866))
* **agent:** bound what dr. octo remembers, and say what the race costs ([ce1a87b](https://github.com/juancavallotti/octo/commit/ce1a87b0e32d5e1c93cc8c75db5024b4f730b79b))
* **agent:** dr. octo is asked a question, and answers in prose ([1b39e9b](https://github.com/juancavallotti/octo/commit/1b39e9bd6be5e807da2eb86242bdd0447e885c0f))
* **agent:** scope dr. octo's memory to the user, and keep email from the model ([04629b7](https://github.com/juancavallotti/octo/commit/04629b7047b772be76a65a65844e347a7f4ae79b))
* **agent:** stream the thinking, which is most of what the model produces ([ea69b5e](https://github.com/juancavallotti/octo/commit/ea69b5ed3d951b6b895db2b97b764b1acbc9d115))
* **logs:** a retention save must name both windows ([37897b2](https://github.com/juancavallotti/octo/commit/37897b23c481f8411e2307a21d0c704224840ecd))
* **orchestrator:** "gone" and "I could not tell" are different answers ([fe73062](https://github.com/juancavallotti/octo/commit/fe73062279e5cef5d0ab933de6d95fa4196dd7fe))
* **orchestrator:** a manually undeployed agent can be deployed again ([78895e5](https://github.com/juancavallotti/octo/commit/78895e50e534f2dc7a384ba2ad4ee4efe1650e51))
* **orchestrator:** a provider change invalidates the stored llm key ([3262c2a](https://github.com/juancavallotti/octo/commit/3262c2a4519b2d21add5ce3396cba1b7fd5d187d))
* **orchestrator:** describe responses as they are actually served ([96cfacc](https://github.com/juancavallotti/octo/commit/96cfaccb1dc5c1addcc86fb5bdb08bf1972e78ce))
* **orchestrator:** five gaps in what installing the agent leaves behind ([ef6ff87](https://github.com/juancavallotti/octo/commit/ef6ff874ddb2f2ec6d713b0798ede83c3693374c))
* **orchestrator:** LOGS_URL is the grant's to set, and nobody else's ([e06e7ec](https://github.com/juancavallotti/octo/commit/e06e7ec7de8f00ba4cec1fa8465bde21e6f44fe9))
* **orchestrator:** make a failed agent install retryable ([26fe96e](https://github.com/juancavallotti/octo/commit/26fe96e099db890c74996e3e1b7e8258fa729765))
* **orchestrator:** redeploy the agent after a manual undeploy ([92e85d7](https://github.com/juancavallotti/octo/commit/92e85d7dddbc209bf9f004d644dc849c1667dba8))
* **orchestrator:** save email settings under a row lock ([2d7ef58](https://github.com/juancavallotti/octo/commit/2d7ef5817320c93c88dce03974abe29afc9edd32))
* **orchestrator:** save llm settings under a row lock ([a916a08](https://github.com/juancavallotti/octo/commit/a916a0860ea34ccc98e8949aac215a4374a6437c))
* **orchestrator:** the agent's provider key must be a valid platform secret name ([f2ecedd](https://github.com/juancavallotti/octo/commit/f2ecedda258de0c781568ecf8dd524cea64866ed))
* **orchestrator:** trim addresses and subject before sending ([e5cf1c7](https://github.com/juancavallotti/octo/commit/e5cf1c796b303cfb19eb080cb0afe98e96127bf6))
* **platform:** a sweep's report does not outlive the sweep ([cbe3ce1](https://github.com/juancavallotti/octo/commit/cbe3ce1128445e9986f693cf17f31600b44bf602))
* **platform:** announce a sweep's outcome, and say 03:00 is a default ([9bea28b](https://github.com/juancavallotti/octo/commit/9bea28bdf204de5924816a980673cdb70dc4711f))
* **platform:** check an agent frame's fields, not just its type ([175cde5](https://github.com/juancavallotti/octo/commit/175cde55d8e08b5c03c583c05d5de7b40b74c625))
* **platform:** classify rest-dynamic in the trace waterfall ([fa24e47](https://github.com/juancavallotti/octo/commit/fa24e47d7d2fe99ec07f485d0706ceb6944823eb))
* **platform:** do not let an admin form save before it has loaded ([5411692](https://github.com/juancavallotti/octo/commit/541169212c07e40318e239c61a71fc0ffcc77e99))
* **platform:** normalise what the admin forms submit ([d55d2bc](https://github.com/juancavallotti/octo/commit/d55d2bc25417f74b7b6057546e85301c8b8d7b4b))
* **platform:** one header on the agent page, and a tab that leads to it ([b6724ca](https://github.com/juancavallotti/octo/commit/b6724ca81030884aee1c2ac25cbb83d6bb5bbb37))
* **platform:** one run at a time, guarded by the controller and not by state ([d6197b1](https://github.com/juancavallotti/octo/commit/d6197b1845ed39e8ac71b5653b1a10f0337d5466))
* **platform:** show the guardrail's reply, and let a stopped run bow out quietly ([497e83e](https://github.com/juancavallotti/octo/commit/497e83ee165d52b15b49335e01bd68c9d4457b5f))
* **platform:** the chat panel needs the write roles, not just a session ([08af560](https://github.com/juancavallotti/octo/commit/08af5605a8b45c46b81e2245d8732c79a143aaca))
* **platform:** two ways the chat panel broke outside a browser tab on https ([8b2d525](https://github.com/juancavallotti/octo/commit/8b2d52550b714defbad26fb65903f25837dd321d))
* **runtime:** a gemini tool call needs an id of its own ([69907ad](https://github.com/juancavallotti/octo/commit/69907adc1cfe72ffd3122a7ba794d3d90153298a))
* **runtime:** a system subject may be published to, not subscribed to ([ccbd9f2](https://github.com/juancavallotti/octo/commit/ccbd9f24c63530de2ed9768e5462a034f15bb62a))
* **runtime:** an echoed reasoning item must carry a summary, even an empty one ([98bb036](https://github.com/juancavallotti/octo/commit/98bb03669c3e0d63ca93507b3e899adbc832cec1))
* **runtime:** close three gaps in what rest-dynamic accepts ([5fdaa60](https://github.com/juancavallotti/octo/commit/5fdaa6059785d687eb64ba081836374e3de103d4))
* **runtime:** drop the "off" alias, and scope the tool-use warning to the model ([ca32f14](https://github.com/juancavallotti/octo/commit/ca32f14fe1e500b899009b0bdd3874251c41b47a))
* **runtime:** let openai and gemini agents actually call their tools ([6408d20](https://github.com/juancavallotti/octo/commit/6408d2055cdaa7795766900ef81d3aba58d19fe9))
* **runtime:** let openai and gemini agents actually call their tools ([08ff0b8](https://github.com/juancavallotti/octo/commit/08ff0b8b5aff281775933016542ff02d9e0c33cb))
* **runtime:** non-Anthropic agents answer in JSON where prose was asked for ([171031e](https://github.com/juancavallotti/octo/commit/171031e2a4cb4d58a32a8d99c5a2041627f30771))
* **runtime:** replay a gemini call id on the call as well as the response ([e45bfa5](https://github.com/juancavallotti/octo/commit/e45bfa5ceb7c8e7f079da0ad6f9e30021f954e04))
* **taskfile:** restart the log aggregator on a cluster deploy ([03c35b6](https://github.com/juancavallotti/octo/commit/03c35b628c61429438fa134e3844ebb59e6689e7))
* **taskfile:** stop hiding rollout restart failures behind || true ([2460d2f](https://github.com/juancavallotti/octo/commit/2460d2f2091e5a7361be363adc082afdf3b6a88d))
* **terraform:** pre-pull the digests the release actually deploys ([3bbf3b9](https://github.com/juancavallotti/octo/commit/3bbf3b9c27749fae213505d0f9023319dd4f3581))
* **terraform:** pre-pull the digests the release actually deploys ([72149ab](https://github.com/juancavallotti/octo/commit/72149ab8bc6a3e7478c6b196e981d27ad5186ecf))
* **terraform:** re-pull when the helper itself changes ([f3bc7b5](https://github.com/juancavallotti/octo/commit/f3bc7b5469d52a20974b4736f0d49f43db08080b))
* **terraform:** stage the octo-pull download outside /tmp ([f315d29](https://github.com/juancavallotti/octo/commit/f315d29b4a7a2f260327ac421e90ad07f78fc482))
* **terraform:** supply the chart's dev-run hash secret ([abc539e](https://github.com/juancavallotti/octo/commit/abc539e995d7b1ddf77931ae7a79051dc04bb3d6))
* **terraform:** supply the chart's dev-run hash secret ([3d338d4](https://github.com/juancavallotti/octo/commit/3d338d40f0e9b559a8944deba69f63b3271cb465))


### Performance

* **platform:** load the chat panel only when it is opened ([3dc36a4](https://github.com/juancavallotti/octo/commit/3dc36a45621825979d680f2618137b6be053ba02))


### Refactoring

* **orchestrator:** the AES-GCM cipher is not the kv package's ([0a9e715](https://github.com/juancavallotti/octo/commit/0a9e7151e5c828d12f9cce5572b6697a6bb6c909))
* **platform:** name the shared button for what it is ([25f7b74](https://github.com/juancavallotti/octo/commit/25f7b745a18c6ca1da168dd5e8d839ccc380deca))


### Documentation

* **agent:** the skills describe the answer slot they teach flows to use ([54370b3](https://github.com/juancavallotti/octo/commit/54370b3e58167c393f35ff44bc211867fa055a40))
* **platform:** data retention is built ([fac0260](https://github.com/juancavallotti/octo/commit/fac0260bc57c57df689106c239c4268565f13e66))
* **platform:** dr. octo reads history, not just live pods ([86ea661](https://github.com/juancavallotti/octo/commit/86ea6618731e439de826b2354affae3ad1aca5c0))
* **platform:** how to install, update, trace and edit dr. octo ([393104c](https://github.com/juancavallotti/octo/commit/393104c786b7569968be2d01aa5decdd18bdc748))
* **platform:** how to talk to dr. octo ([36a1f4e](https://github.com/juancavallotti/octo/commit/36a1f4eb864e23f7ff501ac97a6eac276d7b0c02))
* **platform:** list the agent module in the orchestrator's route table ([4b8c18b](https://github.com/juancavallotti/octo/commit/4b8c18b434c4e5f59f2971ba206f1f941580a500))
* **platform:** list the openapi module, and what still serves without a database ([1febc83](https://github.com/juancavallotti/octo/commit/1febc83d1c0f4075d8fb9d8a86f4a84358ecdb61))
* **platform:** name all three labels the one button takes ([c5192be](https://github.com/juancavallotti/octo/commit/c5192be29b846b0a44073b1dd34f6e8c817babce))
* **platform:** retention, and what a sweep takes with it ([4ff23fc](https://github.com/juancavallotti/octo/commit/4ff23fc1a32e6e84f1d72ee415694a6f5e9af672))
* **platform:** the agent ships traced, and why that is backwards on purpose ([68902df](https://github.com/juancavallotti/octo/commit/68902df1919ed72bdd6a72930d2480f345f37366))
* **platform:** the api description, and how to read part of it ([8f770d5](https://github.com/juancavallotti/octo/commit/8f770d563a9903e3e9dad24cdbb06fd08f204a17))
* **platform:** the llm key now has a consumer, and a provider switch clears it ([a4d7fc2](https://github.com/juancavallotti/octo/commit/a4d7fc2ac37921db28b79d135d5a8d2edf0e0f79))
* **platform:** the logs api describes itself ([78781de](https://github.com/juancavallotti/octo/commit/78781de1ebf89054efc83d6058972b5d09b835bb))
* **platform:** what a deployment may reach on the platform ([ccccd1e](https://github.com/juancavallotti/octo/commit/ccccd1ec2127979c88bcba65383f992001feb8d1))
* **platform:** what dr. octo remembers, and what that does not mean ([61a4a56](https://github.com/juancavallotti/octo/commit/61a4a569ff38cd7df7f2d403c5562f72ca126f0a))
* **platform:** what the observability grant does and does not widen ([071cf67](https://github.com/juancavallotti/octo/commit/071cf671d58417ac4988c2cd144e3eaf594ee7bf))
* **platform:** where the agent's edits go when you reinstall him ([b1c3929](https://github.com/juancavallotti/octo/commit/b1c392989ba5be5a18f4abc3444e6895d9337da9))

## [0.8.0](https://github.com/juancavallotti/octo/compare/v0.7.0...v0.8.0) (2026-08-10)


### ⚠ BREAKING CHANGES

* **helm:** orchestrator.devRuns.enabled now defaults to true, so the chart requires orchestrator.devRuns.hashSecret — it refuses to render without one, by design (rotating it breaks every webhook registered against an existing dev-run hostname). The cloud profiles (gke-autopilot, gke-standard, eks) inherit the new default and must now be given a hashSecret, alongside the baseDomain and clusterIssuer they already require. An install that does not want the editor's Run sets orchestrator.devRuns.enabled: false.
* **helm:** require a Postgres password instead of shipping one
* **helm:** stop defaulting the ingress class to traefik

### Features

* **ai-agent:** events route with streamed model output ([cacbe24](https://github.com/juancavallotti/octo/commit/cacbe24b5ec98e2d79f6a8d923465da554556199))
* **ai-agent:** stream agent events over SSE ([992db1f](https://github.com/juancavallotti/octo/commit/992db1f5571a0cff8c3593bd2d564af505d10d42))
* **ai:** trace every model call, not just the agent's turns ([af4f35e](https://github.com/juancavallotti/octo/commit/af4f35ec41a1bfb8d9631061ee0bcc741ad4454c))
* **ai:** trace every model turn ([adbabc6](https://github.com/juancavallotti/octo/commit/adbabc6c4c4f54f89b6bde2cf061285d8fdc4c91))
* **api:** fetch one trace's records ([5888330](https://github.com/juancavallotti/octo/commit/58883305e6b1e26e6853d4605db69991e6441c9f))
* **api:** list an app's traces with filters and keyset paging ([5fcf975](https://github.com/juancavallotti/octo/commit/5fcf97575757de81603e794e098e96e8db046d39))
* **api:** list the apps that have traces ([b504f13](https://github.com/juancavallotti/octo/commit/b504f13d9513d308dbb311ae8932539d710a9d41))
* **connectors:** trace source admission and response ([9572f2b](https://github.com/juancavallotti/octo/commit/9572f2ba7c658bb5e5a66abd0d746ddc65f63c77))
* **core:** expose the trace publisher as a runtime service ([811a543](https://github.com/juancavallotti/octo/commit/811a5431e64a666bc4f01c65c48ef2858eafa7e3))
* **core:** tell a block where it sits ([3d0ce08](https://github.com/juancavallotti/octo/commit/3d0ce08b4c8db4d26ced038d109f180b1844b602))
* **core:** the trace record, publisher and buffered driver ([14df221](https://github.com/juancavallotti/octo/commit/14df2219be3895e7a840a076564917d1983ab056))
* **cost:** keep price history in the database ([88cec04](https://github.com/juancavallotti/octo/commit/88cec04c251a00d0f37c72ff63c1372d1846075c))
* **cost:** price a model call from what the provider charged ([f7d9e45](https://github.com/juancavallotti/octo/commit/f7d9e459f7f07a94c59b58d9face85db816246c0))
* **cost:** read the public price catalogue ([b6470d8](https://github.com/juancavallotti/octo/commit/b6470d8f44517e08ab365cbd6ca7b5caa0269e11))
* **cost:** refresh prices on a schedule without locking readers ([8262de7](https://github.com/juancavallotti/octo/commit/8262de779f1dcde7d58621f356334037c13b2306))
* **cost:** resolve a model id to a rate ([3fc5d0b](https://github.com/juancavallotti/octo/commit/3fc5d0bb86377b37bfa5c36ad30a49f1242437b8))
* dev runs — move the editor's running app out of the BFF pod ([7fd706c](https://github.com/juancavallotti/octo/commit/7fd706cddb0709c3e64b001fe7670702423489bc))
* **dolphin:** let a case un-mock a block inherited from the file ([26b3009](https://github.com/juancavallotti/octo/commit/26b3009df21c4bafb37b1c47efabd0511b55cafb))
* **dolphin:** let a case un-mock a block inherited from the file ([f444e39](https://github.com/juancavallotti/octo/commit/f444e39df19a68b7d5e7f7ebf5145f959640ed15))
* **editor:** mongodb palette group and icon ([857dbb9](https://github.com/juancavallotti/octo/commit/857dbb9419ba8c47f33e0d32ceb2f504d7af2f82)), closes [#175](https://github.com/juancavallotti/octo/issues/175)
* **editor:** show a starting spinner while a run comes up ([6fb6386](https://github.com/juancavallotti/octo/commit/6fb638642b6f31876f4dd37b65e3ce763049f311))
* **editor:** un-mock a block for one case from the Testing tab ([b3a53b7](https://github.com/juancavallotti/octo/commit/b3a53b766d26b67d0dba05f12419725f8b30094e))
* Gateway API — emit HTTPRoute instead of Ingress ([282e2d2](https://github.com/juancavallotti/octo/commit/282e2d2a1a8790878d1a7908ad8b224caba12a80))
* **helm:** configure the trace consumer and the price refresh ([684b395](https://github.com/juancavallotti/octo/commit/684b395bd7d060be82d8420e33882cde3921b071))
* **helm:** default dev runs on for the PaaS chart ([8fa6bcb](https://github.com/juancavallotti/octo/commit/8fa6bcbd18671debec26c7c0fcf39d70863edfeb))
* **helm:** dev-run images and settings ([f7e90b2](https://github.com/juancavallotti/octo/commit/f7e90b2b62e7c6938129663da650592eddd3d8f9))
* **helm:** require a Postgres password instead of shipping one ([6a275d3](https://github.com/juancavallotti/octo/commit/6a275d337e4d59f9d39f2a269992dbf5e2bd139d)), closes [#203](https://github.com/juancavallotti/octo/issues/203)
* **helm:** route through Gateway API when networking.mode is gateway ([a3e2fe8](https://github.com/juancavallotti/octo/commit/a3e2fe8a12dfa74a440b7f0efa9e3b0b88dbd9be))
* **http:** server-sent events on the http route source ([6f1af17](https://github.com/juancavallotti/octo/commit/6f1af17945d63b007d33fb93f959f0e431c75757))
* **http:** sse-event block ([9c27b38](https://github.com/juancavallotti/octo/commit/9c27b38966dd2186658d9bc9fba4d4714905fa0d))
* **ingest:** consume internal.traces into the trace store ([ea694af](https://github.com/juancavallotti/octo/commit/ea694afee705b1aa559ada339cc8d88b6ca6a2a5))
* **ingest:** decode a trace record off the wire ([8b6b9ee](https://github.com/juancavallotti/octo/commit/8b6b9eeb6b99713dc81f66ec317fe0ceb11317d5))
* **ingest:** resolve a deployment to its integration ([1bc9d23](https://github.com/juancavallotti/octo/commit/1bc9d234b31143f9548bcd5ec3dee9400a3a5ebc))
* **k8s:** ship traces to the internal.traces subject ([f425cac](https://github.com/juancavallotti/octo/commit/f425caccf9fe3a9bf14d81c23ed823c6813a8b83))
* **kube:** run a deployment's pods with tracing on ([5b3913e](https://github.com/juancavallotti/octo/commit/5b3913e2f4f3ac4301262559465d022e46d02ea0))
* **llm:** report the model each turn was served by ([2aeca29](https://github.com/juancavallotti/octo/commit/2aeca295604c0d06eb0654de5c7af3f50db20ae2))
* **llm:** report what an embedding cost ([8d357e3](https://github.com/juancavallotti/octo/commit/8d357e325432f5376332cddb33c8b05ef2375c94))
* **llm:** streaming, thinking, and token usage across the three providers ([335a527](https://github.com/juancavallotti/octo/commit/335a52743f0b94497ab88b12a98ee1030609257f))
* **logs:** price a call from the provider it reported, not the rate that matched ([eeadc94](https://github.com/juancavallotti/octo/commit/eeadc94f6d7ba26310a19a2fe6526c1ef7c2133b)), closes [#254](https://github.com/juancavallotti/octo/issues/254)
* **logs:** price cache writes at the published write rate ([8feaec8](https://github.com/juancavallotti/octo/commit/8feaec8541e7817677db419a3b7f62585575d54d)), closes [#253](https://github.com/juancavallotti/octo/issues/253)
* **logs:** serve traces alongside logs ([028f99e](https://github.com/juancavallotti/octo/commit/028f99e535919f04f84ef9b08f8c5b717cfdbc17))
* **logs:** store the cache-write count beside the other three ([8c16ae3](https://github.com/juancavallotti/octo/commit/8c16ae3a4aafd0a0cb1ed3ea3cd1e6b88c0cf24f)), closes [#253](https://github.com/juancavallotti/octo/issues/253)
* **mcp:** accept a null mock on set_test_case ([231c691](https://github.com/juancavallotti/octo/commit/231c6917f9d6268c23cc8bf16bf63559d3cf1337))
* **mongodb:** a MongoDB connector with find/insert/update/delete/aggregate blocks ([2eb1de9](https://github.com/juancavallotti/octo/commit/2eb1de96208c9ea8f99740b1041badfcb8a1afc8))
* **mongodb:** add the aggregate block ([836bf94](https://github.com/juancavallotti/octo/commit/836bf94888792c57dc46890ae34520b45f5c360b)), closes [#175](https://github.com/juancavallotti/octo/issues/175)
* **mongodb:** add the connector ([0de2069](https://github.com/juancavallotti/octo/commit/0de2069b6de32c1586466235ae541d305c983b17)), closes [#175](https://github.com/juancavallotti/octo/issues/175)
* **mongodb:** add the delete block ([b4caf45](https://github.com/juancavallotti/octo/commit/b4caf45842ea36920646f9fa83b872b1faf3b886)), closes [#175](https://github.com/juancavallotti/octo/issues/175)
* **mongodb:** add the find block ([433c2d4](https://github.com/juancavallotti/octo/commit/433c2d4a520c52ae04bb5d64c57a21005fb5c278)), closes [#175](https://github.com/juancavallotti/octo/issues/175)
* **mongodb:** add the insert block ([1d811e7](https://github.com/juancavallotti/octo/commit/1d811e7932e8e7b6b5f661aef0b6d1f23556877c)), closes [#175](https://github.com/juancavallotti/octo/issues/175)
* **mongodb:** add the update block ([0e3cc3c](https://github.com/juancavallotti/octo/commit/0e3cc3c222c9fcd97446972fdfcd073224d98565)), closes [#175](https://github.com/juancavallotti/octo/issues/175)
* **mongodb:** bound an aggregation with a limit ([160353a](https://github.com/juancavallotti/octo/commit/160353aa26b9cb041bf85dbb988aa906b0a149c9))
* **mongodb:** make the startup ping optional ([a11ffac](https://github.com/juancavallotti/octo/commit/a11ffac1a7c08eca290e11654d978ae5883b8d0e)), closes [#175](https://github.com/juancavallotti/octo/issues/175)
* **mongodb:** the extended JSON bridge and block helpers ([cb1a098](https://github.com/juancavallotti/octo/commit/cb1a0984c570f4ed87b40253813cd48f6ef196f2)), closes [#175](https://github.com/juancavallotti/octo/issues/175)
* **octo:** wire --traces into the runtime CLI ([8e6edd6](https://github.com/juancavallotti/octo/commit/8e6edd65bc17455678f439725b723af4f006407d))
* **orchestrator:** attach imagePullSecrets to integration pods ([d98990f](https://github.com/juancavallotti/octo/commit/d98990f83524fc3a3c317988f05ba0064f5f2c0e)), closes [#203](https://github.com/juancavallotti/octo/issues/203)
* **orchestrator:** dev-run API and wiring ([87dc736](https://github.com/juancavallotti/octo/commit/87dc736e2402657eed19508fa7cccc7856dfa4d0))
* **orchestrator:** dev-run identity and lifecycle service ([3b12b43](https://github.com/juancavallotti/octo/commit/3b12b439cda4a9f8b7e94502b340c09288d43254))
* **orchestrator:** dev-run pod spec and status ([a2c783d](https://github.com/juancavallotti/octo/commit/a2c783d159135cc9167cdb275d1b343740e0cc8e))
* **orchestrator:** make tracing a per-deployment setting ([5761bb1](https://github.com/juancavallotti/octo/commit/5761bb1ce39e3353d44d4c7b0c1f72baa18fef54))
* **orchestrator:** publish external endpoints through Ingress or Gateway API ([06c64dc](https://github.com/juancavallotti/octo/commit/06c64dc2ae980e538194210963ddeca5d6e4a51d))
* **platform:** classify what a trace's time was spent on ([7b11d15](https://github.com/juancavallotti/octo/commit/7b11d15581fd336a6fb9e9cca3041ae682c2056b))
* **platform:** MCP runs apps as dev runs ([f929024](https://github.com/juancavallotti/octo/commit/f92902430aab98aec55df4b75a0cf57878659ce4))
* **platform:** one app's traces, filtered and paged ([b00a80d](https://github.com/juancavallotti/octo/commit/b00a80d50751b4e641180156f41d68b5fd22bce2))
* **platform:** open a span and see what it carried ([aa0027f](https://github.com/juancavallotti/octo/commit/aa0027f9dcefe479a9328eb56b136787bc5acebf))
* **platform:** read a block's address out of a trace record ([62982b5](https://github.com/juancavallotti/octo/commit/62982b5060728e7a2fb024d9518f6d6ea166b9cc))
* **platform:** rebuild a trace into a waterfall ([a8fb1a6](https://github.com/juancavallotti/octo/commit/a8fb1a6f8786ac391fe9d0324486b04ad6a0ae9e))
* **platform:** run apps as dev runs ([3ff6176](https://github.com/juancavallotti/octo/commit/3ff617679ed603763c74025059d76f59fc7eb43e))
* **platform:** show cache writes in the record inspector ([912cb03](https://github.com/juancavallotti/octo/commit/912cb03f70f051740dcfaadb57b72d9e30eeeb96)), closes [#253](https://github.com/juancavallotti/octo/issues/253)
* **platform:** switch tracing on from the deploy and rollout dialogs ([69e9e9f](https://github.com/juancavallotti/octo/commit/69e9e9fdd2382ce4d97d80d6ee8feda0f9de08a7))
* **platform:** the Traces route and the apps that have traces ([2e1c6f9](https://github.com/juancavallotti/octo/commit/2e1c6f9b78365a663a03dac6166454e2bd5fe8ea))
* **platform:** the traces service client ([e986693](https://github.com/juancavallotti/octo/commit/e9866934e3575c0323e1c17d80947c3549aeb212))
* **platform:** the Traces tab — app list, trace list, waterfall, summary ([7998d6b](https://github.com/juancavallotti/octo/commit/7998d6b35f5d1dbbb503762b75c660840566d8b5))
* **platform:** the waterfall ([8bfb529](https://github.com/juancavallotti/octo/commit/8bfb529600571ecfcd249d4450bf061b6247eaa1))
* **platform:** what a trace adds up to ([ab0f326](https://github.com/juancavallotti/octo/commit/ab0f326610e443080a7a9248efb8217a5e6a64c5))
* price the cache-write tokens Anthropic reports ([652df33](https://github.com/juancavallotti/octo/commit/652df33654f024a1802d6c36f6d1dceda0ce4d5a))
* **repo:** batch-insert trace records and roll their traces up ([c77c54a](https://github.com/juancavallotti/octo/commit/c77c54a97b6f5960c39d2643bf9d780cc917171a))
* **runtime:** a connector can name its vendor family ([7c11c8e](https://github.com/juancavallotti/octo/commit/7c11c8eda989821db1616390f73a69ee9057c5d6)), closes [#254](https://github.com/juancavallotti/octo/issues/254)
* **runtime:** carry Anthropic's cache-write token count ([0ebdfa8](https://github.com/juancavallotti/octo/commit/0ebdfa8c106424f3883e739ae2d5328c08dfa96c)), closes [#253](https://github.com/juancavallotti/octo/issues/253)
* **runtime:** llm.turn and llm.embed carry the provider ([9ccf3ef](https://github.com/juancavallotti/octo/commit/9ccf3efd1f20a53415d3c7d5139b36523bb49743)), closes [#254](https://github.com/juancavallotti/octo/issues/254)
* **runtime:** mint a trace id at the flow boundary and carry it across joins ([21680fc](https://github.com/juancavallotti/octo/commit/21680fc16a58bf6d565bdb4bf8a4968b131ddf0a))
* **samples:** mongodb orders sample ([b99320d](https://github.com/juancavallotti/octo/commit/b99320d9609fd4120635c790f606ca85d5899a2f)), closes [#175](https://github.com/juancavallotti/octo/issues/175)
* **services:** the tracing hosted service ([ff7aee6](https://github.com/juancavallotti/octo/commit/ff7aee6122c8847b1c8dd5dcd576e198e4007e5a))
* **sidecars:** dev-run workspace management ([b24b25a](https://github.com/juancavallotti/octo/commit/b24b25aed9fd3d6edea031f47a26a309ede3b327))
* **sidecars:** new module and dev sidecar scaffold ([1c5dc71](https://github.com/juancavallotti/octo/commit/1c5dc718e8660f20b4f9e42cbfb7518d6be54338))
* **sidecars:** orchestrator bundle client and reload coordination ([165d9d1](https://github.com/juancavallotti/octo/commit/165d9d11f61896652a059a9ef090975676dad7aa))
* **sidecars:** reload command and diagnostics API ([6f3155a](https://github.com/juancavallotti/octo/commit/6f3155a82a0a9cd7763267a6bb3b49fcf3b659cf))
* **sql:** the trace, summary and LLM price tables ([74d0ac7](https://github.com/juancavallotti/octo/commit/74d0ac70e66254ba2acb780fdf41e10ecde9d97a))
* **standalone:** write traces to a JSONL file ([05173bd](https://github.com/juancavallotti/octo/commit/05173bd0444928fcb1b6eef79dd662e82a3266ab))
* **types:** add the llm.embed trace kind ([af31349](https://github.com/juancavallotti/octo/commit/af31349be7fbbd823a26ef6311e0cd93f94a6612))


### Bug Fixes

* address CodeRabbit review on the Gateway API work ([4056935](https://github.com/juancavallotti/octo/commit/4056935434ba473ace4488b85ab733b9df666073))
* **ai:** keep a stopped run's memory replayable, and correct the streaming docs ([5fd2c2a](https://github.com/juancavallotti/octo/commit/5fd2c2aa0313616335110924407f8b155ed0e106))
* **api:** reject a backwards from/to window on the trace list ([6745768](https://github.com/juancavallotti/octo/commit/67457682b7eb6e36e5119e7fe252fe647769ab8e))
* **bundle:** keep the Expire error body for its snippet ([483e8a1](https://github.com/juancavallotti/octo/commit/483e8a18878d8f9a7f9b0800c5d3bfd7c619a864))
* **ci:** drop the NOTES dry run — helm lint already renders it ([10e9472](https://github.com/juancavallotti/octo/commit/10e94722abad7e972e9ef760ad13b98d84468433)), closes [#202](https://github.com/juancavallotti/octo/issues/202)
* **ci:** stamp every chart version, and stop eating the comments ([74e1d69](https://github.com/juancavallotti/octo/commit/74e1d69485c7c7e4d05f5d66365a6c3f297efd37))
* **ci:** stamp every chart version, and stop eating the comments ([c6578df](https://github.com/juancavallotti/octo/commit/c6578df2cd835c6e023c27469bd4064784fceb7d))
* **core:** announce dropped trace records at shutdown ([756a533](https://github.com/juancavallotti/octo/commit/756a533e6ef5bc1cbbb5568d78e7d797aac5b764))
* **cost:** record a refresh outcome that shutdown interrupted ([086b153](https://github.com/juancavallotti/octo/commit/086b153506a7a45ef40e741dde569f790d71a715))
* **devrun:** detach and bound the save-triggered reload fan-out ([6e2b5fd](https://github.com/juancavallotti/octo/commit/6e2b5fd3492dd026e6d12a2b8be4bfb5511cc822))
* **devrun:** keep the dev-env resource last so it always wins ([1dc758a](https://github.com/juancavallotti/octo/commit/1dc758ab4a4f4500e76fd1f2c99467549a8eee85))
* **devrun:** never reap a dev run with no timestamps ([4ea9275](https://github.com/juancavallotti/octo/commit/4ea9275f02240dbe8b8fb93ea6e6c70ddff823f5))
* **devspace:** put the deployment namespace where v2beta1 expects it ([137f5f6](https://github.com/juancavallotti/octo/commit/137f5f689245e415b1f939ba3d47ac7c7d63335f))
* **editor:** do not offer a file-level null as a mock to lift ([51badef](https://github.com/juancavallotti/octo/commit/51badeff1568fdabd3ae4d0f86575ee46de18ec5))
* **editor:** don't crash the console panel when localStorage is unavailable ([b03555c](https://github.com/juancavallotti/octo/commit/b03555c2d8d13563f0b9afa2628ebdccfcb9377c))
* **editor:** reset the run when the open integration changes ([eb297ee](https://github.com/juancavallotti/octo/commit/eb297eea6c3b427b7507438e43e0a8b54d6ffd36))
* **editor:** reveal a starting dev run's public URL without a reload ([1e5c84d](https://github.com/juancavallotti/octo/commit/1e5c84d60798cd9afa65bb56322ac2d2636d9963))
* **helm:** address review — TLS-none scheme, secret docs, nil assertion ([1748b55](https://github.com/juancavallotti/octo/commit/1748b550e9ffe4fe9ae6e217884082e15a83e52e))
* **helm:** let a wildcard certificate be referenced, not only issued ([298aeba](https://github.com/juancavallotti/octo/commit/298aeba3d8326f9a22c4ed054f70fd7a49c9a3bf))
* **helm:** make NOTES.txt tell the truth about TLS ([2bac106](https://github.com/juancavallotti/octo/commit/2bac1061d39bccb69be5571cadf6ba47b84e7f06)), closes [#202](https://github.com/juancavallotti/octo/issues/202)
* **helm:** stop defaulting the ingress class to traefik ([ed1649c](https://github.com/juancavallotti/octo/commit/ed1649c218cc8a96b9225326fe7e9d338a24acb9)), closes [#202](https://github.com/juancavallotti/octo/issues/202)
* **http-client:** a failed REST call names the URL it actually requested ([a0484e0](https://github.com/juancavallotti/octo/commit/a0484e0aa94b519cde0a2223a93bc7a3eaf03524)), closes [#264](https://github.com/juancavallotti/octo/issues/264)
* **http-client:** a resolved request target is always an absolute path ([ce6ddf5](https://github.com/juancavallotti/octo/commit/ce6ddf510c9f5e170fb88bb876ad86fe8c293656)), closes [#264](https://github.com/juancavallotti/octo/issues/264)
* **http-client:** drop userinfo entirely from a reported URL ([716b52f](https://github.com/juancavallotti/octo/commit/716b52fdb7a0084fd2a560033a981bb603df104d))
* **http-client:** resolve a relative request target against the base URL ([25735b1](https://github.com/juancavallotti/octo/commit/25735b19e9000282abed78eb08c7491bdea7d93a))
* **http:** fail an address that names no stream, and stop recommending tokens in URLs ([7924189](https://github.com/juancavallotti/octo/commit/7924189debb1ac91bcabceb05731896eb9a35e21))
* **http:** keep render failures off the ifClosed path, and claim the response atomically ([26eb56c](https://github.com/juancavallotti/octo/commit/26eb56c44f10c9589480615e95a488e2d5d2f455))
* **http:** never throw on a null or non-object failure body ([0f0315b](https://github.com/juancavallotti/octo/commit/0f0315bb6c7dd98d54b7f879df580490889830e2))
* **httpx:** flush the stream header before the first body byte ([ac63cf6](https://github.com/juancavallotti/octo/commit/ac63cf685c892518241abe53afaa5aca7834ffa6))
* **ingest:** don't write a trace batch under a cancelled context ([2c03de5](https://github.com/juancavallotti/octo/commit/2c03de59d19bcc21d608de118f6e1248094dc8d9))
* **llm:** re-check the thinking budget against the request that is being sent ([fbbbed3](https://github.com/juancavallotti/octo/commit/fbbbed3b523922bbc06d58bde87afe4c9a7a966f))
* **logs:** a blank reported provider falls back rather than counting as one ([24e2638](https://github.com/juancavallotti/octo/commit/24e2638e8dcc389c46537086864ee1c9d4184ca1))
* **logs:** a log page boundary neither skips nor repeats a tied timestamp ([f88857b](https://github.com/juancavallotti/octo/commit/f88857b6d52d06d91029d9329d4f2fd4cfa6db95)), closes [#257](https://github.com/juancavallotti/octo/issues/257)
* **logs:** bound a shutdown by the flush budget, not by a single write's timeout ([535aed6](https://github.com/juancavallotti/octo/commit/535aed6a6972262668def51165e8fceccd1421b2))
* **logs:** break log paging ties on id ([3a8ff85](https://github.com/juancavallotti/octo/commit/3a8ff85fda7409643a0e3fc25fbfa59076a379e0))
* **logs:** close the gaps a review found ([5bce1e9](https://github.com/juancavallotti/octo/commit/5bce1e946195a53e7d5502d7462aca6afd24b2f4))
* **logs:** shed log records instead of blocking the NATS callback ([304f2c1](https://github.com/juancavallotti/octo/commit/304f2c1392a5fd801247fb65a12e7ea888f7009e)), closes [#261](https://github.com/juancavallotti/octo/issues/261)
* **logs:** stop losing log records on shutdown and under load ([7fcd4ba](https://github.com/juancavallotti/octo/commit/7fcd4babc03dd84c8d35d079960734a2e886acb5))
* **logs:** write the log records already taken off the wire before shutting down ([59fe541](https://github.com/juancavallotti/octo/commit/59fe5413e22c419968c024586074130e20810050)), closes [#260](https://github.com/juancavallotti/octo/issues/260)
* **mcp:** don't gate a run on the local one-shot binary ([963759d](https://github.com/juancavallotti/octo/commit/963759dc26ceca0ec1c659416f8492a0dd7202de))
* **mongodb:** match the connection-string scheme exactly ([fb2454f](https://github.com/juancavallotti/octo/commit/fb2454f05f9195407c653d8772d74ed731fbeae1))
* **orchestrator:** a rollout that cannot record its settings must not report success ([01bcc86](https://github.com/juancavallotti/octo/commit/01bcc868aa552c4918de8c3815c9102f522fd3d6))
* **orchestrator:** a rollout that cannot record itself must not report success ([adf38bc](https://github.com/juancavallotti/octo/commit/adf38bc374e622f1945faf2e054921e9562f6a68)), closes [#265](https://github.com/juancavallotti/octo/issues/265)
* **orchestrator:** check what the tests close ([deabf31](https://github.com/juancavallotti/octo/commit/deabf31f900886a625f88798a46b919261b2cd09))
* **orchestrator:** clear the lint findings and run the module in CI ([73c3f7b](https://github.com/juancavallotti/octo/commit/73c3f7b7a2c6ea9c94c471d1b57e03719d0bb23a))
* **orchestrator:** convert the wire structs, and drop the embedded selectors ([b739e44](https://github.com/juancavallotti/octo/commit/b739e447077fe7a32f0764e013e9c59f221562a4))
* **orchestrator:** gofmt the fakeRepo struct ([874fb4b](https://github.com/juancavallotti/octo/commit/874fb4bd75e6e46f4c20e0973bd0d9f59afa34c4))
* **orchestrator:** gofmt the fakeRepo struct ([4ea1c69](https://github.com/juancavallotti/octo/commit/4ea1c69adb34da3d55c3cd73d13e4507ff9bbd8d))
* **platform:** CodeRabbit findings on the Traces tab ([44ea2c1](https://github.com/juancavallotti/octo/commit/44ea2c1bb7b81a0e86f7678029ad3099d35b061e))
* **platform:** don't abort the trace queries by navigating on mount ([4cd8aa9](https://github.com/juancavallotti/octo/commit/4cd8aa9e2904539fc75ced154e4080354eb3da1f))
* **platform:** mark a timed-out log read as truncated ([f00be79](https://github.com/juancavallotti/octo/commit/f00be791ff15f4bb68ead1f5e5139390420bd3cc))
* **reload:** detach coalesced rounds from the request context ([5c2994e](https://github.com/juancavallotti/octo/commit/5c2994e37ec8a3b0dc12182086d80484b5d4af6e))
* **run-host:** clamp a caller's test timeout and parallelism ([874c78d](https://github.com/juancavallotti/octo/commit/874c78de871dd1fd1eeb6d6a16fda59931dd6c3e))
* **run-host:** pin the octo and TMPDIR invariants past the caller's env ([d1b3222](https://github.com/juancavallotti/octo/commit/d1b322275745d8c1a7207a2776cc11a8c441ff6e))
* **run-host:** stage every test suite to a unique path ([195e237](https://github.com/juancavallotti/octo/commit/195e23708d178752ebb0de06a6bda9d0f93b020f))
* **run-host:** validate the eval envelope shape before trusting ok ([3c146a1](https://github.com/juancavallotti/octo/commit/3c146a1e070e808a8bae55106466f11e2ac3acc1))
* **run-host:** validate the report's shape before mapping it ([2ec694d](https://github.com/juancavallotti/octo/commit/2ec694d38bd6f25cc188a8ee079fcf326cf76ef7))
* **runtime:** report a failure to close the trace sink ([c6aafe3](https://github.com/juancavallotti/octo/commit/c6aafe3348cc09d5c32f880fff1271006adcc73d))
* **services:** register the trace listeners exactly once ([52fbf2b](https://github.com/juancavallotti/octo/commit/52fbf2b31b9bbef508a89d5d0c92232d3b120554))
* **sidecar:** bound request body, response, and idle connections ([974401c](https://github.com/juancavallotti/octo/commit/974401c2b39d95a76b553afc0001f347afd18df5))
* **standalone:** do not fsync a trace pipe ([02f58b4](https://github.com/juancavallotti/octo/commit/02f58b49f8e2b4c36579d6d44e25af36520809b1))
* **standalone:** don't let a failed reaper sweep crash the process ([96851a8](https://github.com/juancavallotti/octo/commit/96851a82c5c59e8d51f696cc969144e69e2dacd5))
* **standalone:** harden the log pipe against errors and runaway lines ([415e7cf](https://github.com/juancavallotti/octo/commit/415e7cf13f61de790ca88b20cefef0f43697bce7))
* **standalone:** narrow a trace file that others can already read ([3df6f1b](https://github.com/juancavallotti/octo/commit/3df6f1b2ff9813d568c7d33d59c8dd04c227a9a5))
* **standalone:** parse the HTTP_PORT default as strictly as the orchestrator ([65edb7c](https://github.com/juancavallotti/octo/commit/65edb7c8de8d3ed0c9eab23e16dbb8c6a037476e))
* **standalone:** serialize a namespace's start, stop and sync ([ef9827c](https://github.com/juancavallotti/octo/commit/ef9827cf8572556d3af035c5f1230017aa92315a))
* **workspace:** reject resources that would merge into the runtime config ([dec21eb](https://github.com/juancavallotti/octo/commit/dec21eb87db5ce1ebbf1f66bc6417c54f5f05d71))


### Refactoring

* **api:** name each handler for the stream it serves ([63e4734](https://github.com/juancavallotti/octo/commit/63e4734f94d9ccb414319825b5c763673d861209))
* **logs:** one keyset cursor codec for both list endpoints ([5aab081](https://github.com/juancavallotti/octo/commit/5aab08106e4e5abe49f46deaaad207283196f064)), closes [#257](https://github.com/juancavallotti/octo/issues/257)
* **logs:** one shedding policy for both ingest consumers ([2670042](https://github.com/juancavallotti/octo/commit/2670042f69f8be9caa0d655fc0436a02f7a20b70)), closes [#261](https://github.com/juancavallotti/octo/issues/261)
* **mcp:** the run host is injected, not assumed ([db0e7dd](https://github.com/juancavallotti/octo/commit/db0e7dd6993a1374ed05930d57a5bfc58e6ea12b))
* **orchestrator:** give kube.New a Config struct ([6503a85](https://github.com/juancavallotti/octo/commit/6503a85def731b60ac022363c7f1bed8f0f32ae6)), closes [#203](https://github.com/juancavallotti/octo/issues/203)
* **platform:** a deployment row's parts are its parts ([57697b9](https://github.com/juancavallotti/octo/commit/57697b9ce7aee6ac185de85538a18befc4868c5b)), closes [#268](https://github.com/juancavallotti/octo/issues/268)
* **platform:** a folder row renders itself ([25f31f8](https://github.com/juancavallotti/octo/commit/25f31f81c8455d605b3e438b144a6cc7c72e06d4)), closes [#268](https://github.com/juancavallotti/octo/issues/268)
* **platform:** a resource's display shape is pure ([7483f38](https://github.com/juancavallotti/octo/commit/7483f38defdc5d96beeadebdcf88bc2ecc14aa8b)), closes [#268](https://github.com/juancavallotti/octo/issues/268)
* **platform:** both deploy dialogs share their input styling and options fetch ([5c1a991](https://github.com/juancavallotti/octo/commit/5c1a991e08e2e3b77cdcbf55ab4e45ff4f01cab3)), closes [#268](https://github.com/juancavallotti/octo/issues/268)
* **platform:** one relativeAge, not four ([6e6c020](https://github.com/juancavallotti/octo/commit/6e6c02047946b6a0d23bba9b8db9192a1987a7d5)), closes [#268](https://github.com/juancavallotti/octo/issues/268)
* **platform:** resolving a drop is a pure function ([b5383ba](https://github.com/juancavallotti/octo/commit/b5383ba9a9dbea090e88c39bf6f834831b3acb9a)), closes [#268](https://github.com/juancavallotti/octo/issues/268)
* **platform:** split the objects browser, and gate lint at zero ([97ba7d4](https://github.com/juancavallotti/octo/commit/97ba7d4489cee0d9ee0967fdd5fabf2a08d01536))
* **platform:** the BFF client is a transport plus three resource groups ([d3a3041](https://github.com/juancavallotti/octo/commit/d3a304145d4bed7dbd86879e2059752b2ee22fc9)), closes [#268](https://github.com/juancavallotti/octo/issues/268)
* **platform:** the deploy form's fields are their own component ([9c89918](https://github.com/juancavallotti/octo/commit/9c899180c90f76142d4229adb187b230d0bc30bc)), closes [#268](https://github.com/juancavallotti/octo/issues/268)
* **platform:** the deployments panel's data is a hook ([2776103](https://github.com/juancavallotti/octo/commit/2776103d50f980df866be240d37ec2d850cd6ee1)), closes [#268](https://github.com/juancavallotti/octo/issues/268)
* **platform:** the integration header owns its own rename ([1c33569](https://github.com/juancavallotti/octo/commit/1c33569ea042c8cbe11e84a30e4399ec795cf3ab)), closes [#268](https://github.com/juancavallotti/octo/issues/268)
* **platform:** the integration tree's data and mutations are hooks ([4cfc0bb](https://github.com/juancavallotti/octo/commit/4cfc0bbbedc4e67143f8c140ad6dec73615a0dd7)), closes [#268](https://github.com/juancavallotti/octo/issues/268)
* **platform:** the manager's toolbar and unavailable state are components ([0b9ad18](https://github.com/juancavallotti/octo/commit/0b9ad1885f85469c93c407ed5ab7fed6387c145f)), closes [#268](https://github.com/juancavallotti/octo/issues/268)
* **platform:** the objects browser's lifecycle is a hook ([d7c02e6](https://github.com/juancavallotti/octo/commit/d7c02e6614e32fd940f101dd2bee928df44e5a89)), closes [#268](https://github.com/juancavallotti/octo/issues/268)
* **platform:** the orchestrator model's types are their own module ([080275e](https://github.com/juancavallotti/octo/commit/080275e147d131345fa09574ace42ff076e43a3e)), closes [#268](https://github.com/juancavallotti/octo/issues/268)
* **platform:** the rollout form is its own file ([1921f6c](https://github.com/juancavallotti/octo/commit/1921f6cfdc924f423c8221ccee710794adb3abb3)), closes [#268](https://github.com/juancavallotti/octo/issues/268)
* **platform:** the run actions' helpers are not server actions ([eed3b3c](https://github.com/juancavallotti/octo/commit/eed3b3c1273ad98aaaecae1f574ce47553b7ff76)), closes [#268](https://github.com/juancavallotti/octo/issues/268)
* **platform:** writing an object is its own hook ([6ff06ed](https://github.com/juancavallotti/octo/commit/6ff06ed5345efc5632d8485dae4234ae54423730)), closes [#268](https://github.com/juancavallotti/octo/issues/268)
* **repo,ingest:** name each type for the stream it handles ([acee3ff](https://github.com/juancavallotti/octo/commit/acee3ff01502487d668f1773c51c95ef495403d9))
* **run-host:** a backend reports the run, the host reports its binaries ([b164aaf](https://github.com/juancavallotti/octo/commit/b164aaf8e8f36ab030a4f6ec7634629aef3b1707))
* **run-host:** split the app runner from execution ([e353a89](https://github.com/juancavallotti/octo/commit/e353a89fa2006f050d725ba4d2757a405c674585))
* **standalone:** lint to zero, and run the app in CI ([a710ce5](https://github.com/juancavallotti/octo/commit/a710ce5662da048b794cae81e15ad34029c02db3))
* **standalone:** own the local app runner ([3d47cb9](https://github.com/juancavallotti/octo/commit/3d47cb91e7cc74adc9bb2004f7a525e55672087e))
* **standalone:** separate what a run is from what starts one ([704bad1](https://github.com/juancavallotti/octo/commit/704bad1b07661fda52c9a32dc9b5324cca13ce77))


### Documentation

* a model call records the provider that served it ([56ec06c](https://github.com/juancavallotti/octo/commit/56ec06c0aa8b89334787c0b094335cd2323fe44c)), closes [#254](https://github.com/juancavallotti/octo/issues/254)
* **ai:** sample streaming an agent's events over SSE ([a9fea49](https://github.com/juancavallotti/octo/commit/a9fea4991f8e0089f0d66b9f515727fe7fb62fc2))
* cache writes are captured and priced ([0f614ba](https://github.com/juancavallotti/octo/commit/0f614ba10aaffa6b75b591cae753df019c11e27c)), closes [#253](https://github.com/juancavallotti/octo/issues/253)
* dev runs ([593475d](https://github.com/juancavallotti/octo/commit/593475d3720d071c5e5d97a7f5985fbf0f38e28f))
* **helm:** LOGS_URL serves traces too, not just logs ([d10b711](https://github.com/juancavallotti/octo/commit/d10b711695ef74628275c2040343c754c0096038))
* **helm:** name the things the chart deliberately does not create ([85274a0](https://github.com/juancavallotti/octo/commit/85274a04cd67b2b2762ac8388ac03e5c057f1741)), closes [#203](https://github.com/juancavallotti/octo/issues/203)
* **helm:** the Gateway API routing mode ([be19282](https://github.com/juancavallotti/octo/commit/be1928271f11618aa646fe9460392b591c01bd6a))
* **helm:** what a mode switch leaves behind ([970000d](https://github.com/juancavallotti/octo/commit/970000d96d35c857fd9dd2ee4efb7cd82d59c9c4))
* **helm:** worked values.yaml per TLS mode, and where certificates come from ([083957f](https://github.com/juancavallotti/octo/commit/083957fd0dfca33101d7fdc7b86b47d19cadf037))
* **http-client:** a path joins the base URL, slash or no slash ([e4839ae](https://github.com/juancavallotti/octo/commit/e4839ae7595c18abe777846b273b55976f2cdc62)), closes [#264](https://github.com/juancavallotti/octo/issues/264)
* **http:** document server-sent events, with a sample and its suite ([e257db3](https://github.com/juancavallotti/octo/commit/e257db3d4dc6d3f35374258938f0ea563e7c8e62))
* **lint:** say which linter set runs where, and why ([183d759](https://github.com/juancavallotti/octo/commit/183d759fe13dea3aae8c7f06ecf438b08f3f6681))
* **logs:** correct three claims about how the consumer behaves ([909b9f1](https://github.com/juancavallotti/octo/commit/909b9f13f8958e4abc08a31d35966539ba670721))
* **logs:** next_before is an opaque cursor, not a timestamp ([b29fc75](https://github.com/juancavallotti/octo/commit/b29fc75574e663c10c04fad90449fa1fe92b00cb)), closes [#257](https://github.com/juancavallotti/octo/issues/257)
* **logs:** say what a NULL cache_write_tokens actually means ([3f468ef](https://github.com/juancavallotti/octo/commit/3f468efbe56a902c444b1bf31039095da7913ecf))
* **mongodb:** fix the delete example and the guide's env block ([7a2b909](https://github.com/juancavallotti/octo/commit/7a2b9093994392dea134749f6838f29952d43ab7))
* **platform:** a rollout that cannot record itself fails ([dfd7fa4](https://github.com/juancavallotti/octo/commit/dfd7fa4806708d6156629eeac6f27fd279198468)), closes [#265](https://github.com/juancavallotti/octo/issues/265)
* **platform:** name the telemetry aggregator once, and say when a call is unpriced ([3b20d99](https://github.com/juancavallotti/octo/commit/3b20d998d1a677c52cfb3fec2d8bc39419dded31))
* **platform:** the trace store and how model calls are priced ([60371c4](https://github.com/juancavallotti/octo/commit/60371c48642efd067212b5e30c47010de6dd195a))
* **platform:** tracing is a troubleshooting tool, not a production setting ([2c5bc93](https://github.com/juancavallotti/octo/commit/2c5bc93d14217c685f5f7b5d30f0d2405d9ce597))
* **run-host:** document the eval argv exposure and its threat model ([01f8cb7](https://github.com/juancavallotti/octo/commit/01f8cb7aeb2894e182644d66591d282ed49a1208))
* **runtime:** count embeddings in the cost query ([4d4ed49](https://github.com/juancavallotti/octo/commit/4d4ed49497dc56969fb85ce299e8fc5501d38dc9))
* **runtime:** record what every model call cost ([ae2de9b](https://github.com/juancavallotti/octo/commit/ae2de9badb92a1b3911194625720317401b36a9a))
* **runtime:** what the log pipeline does under pressure ([c63bc75](https://github.com/juancavallotti/octo/commit/c63bc7526250645f5aa959959852d9dc286d4f34))
* stop describing the ingress as Traefik outside the GCP guide ([7705f97](https://github.com/juancavallotti/octo/commit/7705f974dee19bdc9cb666ee971ba05534833d08)), closes [#202](https://github.com/juancavallotti/octo/issues/202)
* **testing:** document un-mocking, and give the SSE suite its file-level mocks back ([c0051ee](https://github.com/juancavallotti/octo/commit/c0051eed70e56a603c5cd582de24b112676dfc26))

## [0.7.0](https://github.com/juancavallotti/octo/compare/v0.6.4...v0.7.0) (2026-08-03)


### ⚠ BREAKING CHANGES

* **deploy:** deploy/terraform/octo.tfvars is replaced by a terraform.tfvars in each root, and `terraform init` now needs -backend-config=../backend.hcl. Copy the new *.example files and re-run `terraform init` before applying.

### Features

* **deploy:** configure editor SSO and mint app secrets in the cluster roots ([053d3cc](https://github.com/juancavallotti/octo/commit/053d3cc551ea38543338887001e1aff83737c8bc))
* **deploy:** deploy the images a build produced, by digest ([cd23f63](https://github.com/juancavallotti/octo/commit/cd23f634eb6e810f979cf0db8512b2923cf00ff4))
* **deploy:** EKS root with VPC, ALB controller, ACM and RDS ([faa8723](https://github.com/juancavallotti/octo/commit/faa8723e2e306b389708aded2a4b6d24e4340f07))
* **deploy:** give the k3s VM a dedicated data disk for Postgres ([408c8c2](https://github.com/juancavallotti/octo/commit/408c8c29944b589b4aa22b8d45d88520252fd2b8))
* **deploy:** GKE cluster, addon and Cloud SQL modules ([4b9fe55](https://github.com/juancavallotti/octo/commit/4b9fe559a78a3841d9d267db9ef92f5ff1c198a4))
* **deploy:** let the k3s VM pin Postgres to a fixed node path ([697f74f](https://github.com/juancavallotti/octo/commit/697f74f8949dd458ff04de20406681e42d562439))
* **deploy:** terraform roots for GKE and EKS, and a real data disk for the k3s database ([88d208f](https://github.com/juancavallotti/octo/commit/88d208f2829732915e1f9dd2a45d66f6ffc4d168))
* **deploy:** terraform roots for GKE Standard and Autopilot ([33284a1](https://github.com/juancavallotti/octo/commit/33284a1473f231436f014d589848148484a19316))
* **helm:** external database support, and stop leaking the password into pod specs ([ed4870f](https://github.com/juancavallotti/octo/commit/ed4870f28a7386ccf8c15d212b74d92564370b84))
* **helm:** ingress TLS modes, extra hosts, GKE CRDs and the networking seam ([219c835](https://github.com/juancavallotti/octo/commit/219c835988f44836c57cee050d77dafe99240a1d))
* **helm:** per-component image registry, digest pinning and third-party mirroring ([f1843f7](https://github.com/juancavallotti/octo/commit/f1843f7080746e62b0bbe4a7c724df729b8191b3))
* **helm:** per-target values profiles for k3d, kind, GKE and EKS ([b238423](https://github.com/juancavallotti/octo/commit/b23842302c6df0af551b9d4abef9b046ab85b297))
* **helm:** per-workload resources, security, scheduling and ServiceAccount knobs ([1dd5505](https://github.com/juancavallotti/octo/commit/1dd55054a80d2381f241a424c07a42b6c88e0ca5))
* **helm:** pin single-node database storage to a fixed host path ([d539d34](https://github.com/juancavallotti/octo/commit/d539d3492bb55e6b4a3963fd9d4ea6b83c65042f))
* **helm:** Service type, NodePorts, annotations and LB settings ([9d84c2c](https://github.com/juancavallotti/octo/commit/9d84c2c50c3a197a0b61e5788929aad70b6ae0e2))


### Bug Fixes

* **deploy:** address review findings on the terraform roots ([87233ec](https://github.com/juancavallotti/octo/commit/87233ecce411e9f0773be622530dfd65f250f35c))
* **deploy:** give EKS public nodes a public IP ([2e39ee4](https://github.com/juancavallotti/octo/commit/2e39ee45d353348f59bcc4b46ab2e6a92031af0b))
* **deploy:** make the EKS DNS records plannable ([b069484](https://github.com/juancavallotti/octo/commit/b06948482f834078ce67f9177ac1acbcafa2d342))
* **deploy:** make the GKE teardown survive its own database ([5b7d2de](https://github.com/juancavallotti/octo/commit/5b7d2de4abe55cd5fdb8bf28b40e1b31b3a3c4d8))
* **deploy:** reject an EKS hostname outside its Route53 zone ([9cf4814](https://github.com/juancavallotti/octo/commit/9cf4814639863d82e511d2b3bda67f44929b7710))
* **deploy:** shorten the EKS cluster key's deletion window ([10c3ca7](https://github.com/juancavallotti/octo/commit/10c3ca730a9ff35d2665ccce553d8a2d83659673))
* **deploy:** sweep orphaned GKE firewall rules before the VPC delete ([be9eb3d](https://github.com/juancavallotti/octo/commit/be9eb3d7741c1d7fb0d4cbeef6372a4586ec3c92))
* **helm:** guard the chart's silent failure modes ([f0fc786](https://github.com/juancavallotti/octo/commit/f0fc786d77c350619c4f50d2bde731235b0351db))
* **platform:** run the editor image as an unprivileged user ([155b724](https://github.com/juancavallotti/octo/commit/155b724d60bbb49eb0979789dfed021f1af9f714))


### Refactoring

* **deploy:** drive local k3d from the chart ([1ce9333](https://github.com/juancavallotti/octo/commit/1ce9333e69300126414cebee85b524716cafae66))
* **deploy:** make the helm-release module cloud-agnostic ([3354e48](https://github.com/juancavallotti/octo/commit/3354e48447489eedcdc205fc471939d8aaee8ed4))
* **deploy:** one tfvars per root, remote state everywhere, pinned providers ([ee8d8a6](https://github.com/juancavallotti/octo/commit/ee8d8a6b67e7b985f4f612362bd7568dbb112cd5))
* **helm:** extract the octo-common library chart ([6c83ffb](https://github.com/juancavallotti/octo/commit/6c83ffb2635c991b14b32504b895785b3718bab7))


### Documentation

* **deploy:** frame the cluster roots as a worked example ([28ac8ac](https://github.com/juancavallotti/octo/commit/28ac8acb6d53160c675268e7c8aef83f84bdd9d2))
* **deploy:** record GKE Standard as validated on a live cluster ([97ba3aa](https://github.com/juancavallotti/octo/commit/97ba3aa2a81fc63149df49f3d0e081ff9162e673))
* **deploy:** terraform provisioning for GKE and EKS ([db2da8d](https://github.com/juancavallotti/octo/commit/db2da8d68697744f3b8dd1296aacf5be3b194007))
* multi-target deployment ([7cabc90](https://github.com/juancavallotti/octo/commit/7cabc90d7a22d17186971f7c562dc588a32e8290))

## [0.6.4](https://github.com/juancavallotti/octo/compare/v0.6.3...v0.6.4) (2026-08-01)


### Features

* **editor:** run every test suite from the header ([d5f8728](https://github.com/juancavallotti/octo/commit/d5f872889b0112f455ffecbb03cb5e2accb13994))


### Bug Fixes

* **editor:** keep the header RUN control in place on the Testing tab ([531a1d1](https://github.com/juancavallotti/octo/commit/531a1d1464b5e2d5a3f82bbdbcd555e93a84c11c))
* **run-host:** scale a test run's wall clock with the suites it names ([7a33b0d](https://github.com/juancavallotti/octo/commit/7a33b0d8dfb31e62a181e8723c9f06c0ededc91c))


### Refactoring

* **editor:** drop the Try button from test expectations ([cd45fd2](https://github.com/juancavallotti/octo/commit/cd45fd2c754d13027afd8a0a2d844d84e09d755d))
* **editor:** let one test run carry many suites ([ae71614](https://github.com/juancavallotti/octo/commit/ae716146e3522ed46e608c3e1c473664712d986c))


### Documentation

* make dolphin a first-class citizen ([8811824](https://github.com/juancavallotti/octo/commit/8811824787193da836107db87417c0d8bb39696c))
* make dolphin a first-class citizen ([98a1664](https://github.com/juancavallotti/octo/commit/98a1664e284921d8371bc27d0d26a2523832445c))

## [0.6.3](https://github.com/juancavallotti/octo/compare/v0.6.2...v0.6.3) (2026-07-31)


### Features

* author and run dolphin tests from the editor ([b05703d](https://github.com/juancavallotti/octo/commit/b05703d2fd3676f746df30b4cf3910913facd5cd))
* **dolphin:** write a machine-readable run report with --report-json ([fe6ecdd](https://github.com/juancavallotti/octo/commit/fe6ecddadcc6cfdb98da96422f5211232cff942d))
* **editor:** add the test-suite store capability ([974ca75](https://github.com/juancavallotti/octo/commit/974ca75a049a04b287300e1739f04329713a561d))
* **editor:** add the Testing tab with a suite rail and YAML view ([f693322](https://github.com/juancavallotti/octo/commit/f693322b2d7c717f4554d6e34e322a70e0540c4f))
* **editor:** assert what a watched block saw ([4d322de](https://github.com/juancavallotti/octo/commit/4d322ded70f392466e46ce027b94c5d334c9aa42))
* **editor:** author a test case from a form ([11a02f1](https://github.com/juancavallotti/octo/commit/11a02f1603283c95942c3c17e5598aa135da351e))
* **editor:** edit a suite's file-level settings ([b30acd6](https://github.com/juancavallotti/octo/commit/b30acd6154a8ee566ccfe3aacfe3be17cd3392eb))
* **editor:** give each browser tab its own runner ([5b90e28](https://github.com/juancavallotti/octo/commit/5b90e286ed62e4ad2fdd0cd510e461c936aea8a2))
* **editor:** mock a block from the suite form ([461974f](https://github.com/juancavallotti/octo/commit/461974fd4f37a4e0c172d056280040a3557b5767))
* **editor:** model and serialize a dolphin test suite ([72ce0c3](https://github.com/juancavallotti/octo/commit/72ce0c385322351a54286e5019d916f574f4caed))
* **editor:** promote a run result into a test case ([68ddbf4](https://github.com/juancavallotti/octo/commit/68ddbf46e71aebb2ecd392c676c2a2c464798ced))
* **editor:** run a suite scenario from the flow ▶ menu ([6af0f83](https://github.com/juancavallotti/octo/commit/6af0f83ce205b9397469e612642797c596ee584d))
* **editor:** run tests from the Testing tab ([9f94b85](https://github.com/juancavallotti/octo/commit/9f94b85a36b3ff8eea38609a38e6765b1179afe8))
* **editor:** try a `that:` expression before running the suite ([d72b8e6](https://github.com/juancavallotti/octo/commit/d72b8e602239b01231149e26000eed23b4ac3c76))
* **mcp:** author and run dolphin test suites ([b60649b](https://github.com/juancavallotti/octo/commit/b60649b44d082e55e0536a9d6843934bb351a471))
* **mcp:** read and write the editor's flow meta ([e0fa200](https://github.com/juancavallotti/octo/commit/e0fa2007e531cfd78a87f82095d7c0f4bb0e1605))
* **mcp:** validate test input flow ([0bd9987](https://github.com/juancavallotti/octo/commit/0bd9987c2c56d48ec903b33bc52a971908718e00))
* **platform:** store dolphin suites as .octo/tests resources ([513193c](https://github.com/juancavallotti/octo/commit/513193c07f3158158543c04548c3f24f16b84557))
* run dolphin suites through the run transport ([56fffc5](https://github.com/juancavallotti/octo/commit/56fffc53a39c72fd73efaf8017c70a069ed18e2a))
* **run-host:** derive a per-tab namespace from the cookie ([b4dd81d](https://github.com/juancavallotti/octo/commit/b4dd81d7501c17473e29e534ca699f7341a0ac4d))
* **run-host:** report dolphin availability to the editor ([e285377](https://github.com/juancavallotti/octo/commit/e285377cc8349ca4af3ed817597f2172a73574c7))
* **run-host:** run dolphin suites with test() ([5f95456](https://github.com/juancavallotti/octo/commit/5f95456ce2ff4c69a5e1d39ce446eebf91ee52ed))
* **standalone:** store dolphin suites beside the flows ([edc39ec](https://github.com/juancavallotti/octo/commit/edc39ecd93cc7003569c45017de1f7b53d69d5cd))


### Bug Fixes

* **dolphin:** attempt all configured report writes ([42e415b](https://github.com/juancavallotti/octo/commit/42e415b16116606547969986352a8709ba772f9f))
* **editor:** clamp a negative crossing count to zero ([3afeb88](https://github.com/juancavallotti/octo/commit/3afeb883710a05ef2566a49f83f56a28a71a7d7a))
* **editor:** don't let a duplicated tab inherit another tab's runner ([5ccc6b5](https://github.com/juancavallotti/octo/commit/5ccc6b5cf5a9f92f9e2f9924727574a9b105dba7))
* **editor:** ignore stale suite run completions ([0bc721e](https://github.com/juancavallotti/octo/commit/0bc721e1dbc16a17f59184e1b55a2f8360c60921))
* **editor:** keep RUN working when a tab id can't be minted ([f57f463](https://github.com/juancavallotti/octo/commit/f57f46313b2fdf1421031f5114d3c2bd08ba5e69))
* **editor:** let the console's Tests tab scroll ([5e74fb2](https://github.com/juancavallotti/octo/commit/5e74fb26dff377cb3462575f7ae87cbe1bff4f05))
* **editor:** prevent suite resurrection on async races ([1be7e52](https://github.com/juancavallotti/octo/commit/1be7e52268966d41e1869e18eb6ac1b638c1f0bb))
* **editor:** quote scaffold flow yaml scalar ([85f00bc](https://github.com/juancavallotti/octo/commit/85f00bc5a09b7e9680cc3b939c9e5b9ef863d8de))
* **editor:** reload suites and flow meta when something else writes them ([9904099](https://github.com/juancavallotti/octo/commit/99040998c0a8bad909a9b0370710b22c60c43453))
* **editor:** render the filtered view-mode options ([785cd7d](https://github.com/juancavallotti/octo/commit/785cd7db48d4b9d58d12a421ed4eea64a25b58f8))
* **editor:** trim case names in duplicate validation ([d33d9cc](https://github.com/juancavallotti/octo/commit/d33d9cc930feaeb3898ab03e963601ea1731fd90))
* **mcp:** re-key flow meta when update_flow renames a flow ([25f6b47](https://github.com/juancavallotti/octo/commit/25f6b47f44f040f2c07436f8310969f7d71883f3))
* **mcp:** report non-object stored vars as text ([ebee4eb](https://github.com/juancavallotti/octo/commit/ebee4eb23238effc8b28b580897f03f50f7fc460))
* **platform:** only claim template resources as suites ([7c18987](https://github.com/juancavallotti/octo/commit/7c18987b5f4ae2666acae4b752a750b9cfdadb9e))
* **run-host:** avoid suite filename collisions ([94defe3](https://github.com/juancavallotti/octo/commit/94defe31b498e79ddcd3e8dbded18b3fb939cf43))
* **run-host:** give each editor run its own admin port ([fab7506](https://github.com/juancavallotti/octo/commit/fab7506563e50da6be75ebbaffb543065fd0d83a))
* **run-host:** roll a start back when a port pool is exhausted ([0f124ae](https://github.com/juancavallotti/octo/commit/0f124ae5c8a338391a2d617ae573d2f4a47e00df))
* **runtime:** survive an admin port that is already taken ([4ff8131](https://github.com/juancavallotti/octo/commit/4ff8131a887d484e1b9b51022385aaf9d4986d17))
* **standalone:** keep *_test.yaml out of the flow list ([3256b44](https://github.com/juancavallotti/octo/commit/3256b44b2b7033d10858f3ca46df26ada00fd9c7))
* stop the monitoring port from blocking a second run ([7957267](https://github.com/juancavallotti/octo/commit/7957267299fc2b1f566e53834a8536c0044a4696))


### Refactoring

* **connectors:** one init per connector module ([41fe232](https://github.com/juancavallotti/octo/commit/41fe232d9ec489f9e52b2583f0d38997ea51b7f3)), closes [#215](https://github.com/juancavallotti/octo/issues/215)
* **core:** move ai-mapping and ai-embed into the engine ([631915a](https://github.com/juancavallotti/octo/commit/631915a30b99792dc8ad5e0a68f57693a6a4f857))
* **core:** one init per module in expr and engine ([1c82ce4](https://github.com/juancavallotti/octo/commit/1c82ce44ca5507fa4fe46ea2aefec3e669b65804)), closes [#215](https://github.com/juancavallotti/octo/issues/215)
* **editor:** expose the meta and suite models on the runtime subpath ([bb7870a](https://github.com/juancavallotti/octo/commit/bb7870a4ef5ec0992c24c468138dbf7b4ba2ff84))
* **editor:** share the dolphin suite naming rule between hosts ([41c0788](https://github.com/juancavallotti/octo/commit/41c07880165644fb8a73296724ea1251b748ae16))
* one init() per loadable module, enforced ([72bbb03](https://github.com/juancavallotti/octo/commit/72bbb03641b700dbf00647cb6116bffbeb06fa75))


### Documentation

* correct the JSON report's shape and the suite-naming advice ([8fd20cd](https://github.com/juancavallotti/octo/commit/8fd20cd0f9f7232305ff010109b1cc5aa6ab3ec3))
* note the one non-manifest init() the allowlist permits ([4f08c0d](https://github.com/juancavallotti/octo/commit/4f08c0df95b007292794b8b1383e649637cba3ac))
* the Testing tab, dolphin's JSON report, and the new MCP tools ([77cc09e](https://github.com/juancavallotti/octo/commit/77cc09e5cc96848ca113aca09dd1e0a4f0957b39))
* write down the one-init-per-module rule ([3b62b1f](https://github.com/juancavallotti/octo/commit/3b62b1fa99ce046e5823ae0aa0703cc95b77703b)), closes [#215](https://github.com/juancavallotti/octo/issues/215)

## [0.6.2](https://github.com/juancavallotti/octo/compare/v0.6.1...v0.6.2) (2026-07-29)


### Features

* **ai:** add ai-embed block ([abf104c](https://github.com/juancavallotti/octo/commit/abf104cab154a1f4289cffde710975ec1b14a6b9))
* **llm/gemini:** implement Embed ([1c8da59](https://github.com/juancavallotti/octo/commit/1c8da591f53846675afd5194b78739c55f26d3bc))
* **llm/openai:** implement Embed ([437d6af](https://github.com/juancavallotti/octo/commit/437d6af0bf46b6746fdf35f8ab6e9f22d425bd15))
* **llm:** add EmbedClient interface and DTOs ([26c3d2f](https://github.com/juancavallotti/octo/commit/26c3d2ff029ef3370f3729375e22bffce16b8878))
* **pinecone:** add connector with eager dimension validation ([99f5f20](https://github.com/juancavallotti/octo/commit/99f5f201c1f6562d2248633184efc2747e393082))
* **pinecone:** add delete block ([a5a3e99](https://github.com/juancavallotti/octo/commit/a5a3e99d84d8c1b77af591ea3a536b914217a15e))
* **pinecone:** add fetch block ([262f8b3](https://github.com/juancavallotti/octo/commit/262f8b381f2e03a35c340e3a5d681761bb46bcf0))
* **pinecone:** add query block ([7dcc28a](https://github.com/juancavallotti/octo/commit/7dcc28a9ccad6b1bc1573e34363f3d4a1120a9e2))
* **pinecone:** add upsert block ([ab008d1](https://github.com/juancavallotti/octo/commit/ab008d1c7d1089ed33cb1f66a717678f086183d3))
* **pinecone:** results to the body, a direct index host, and review fixes ([c3e6cc6](https://github.com/juancavallotti/octo/commit/c3e6cc63a4d2c794f6d1bb7ab4c3c9bc2c7ad38e))
* **runtime:** register pinecone package ([a6f3d5c](https://github.com/juancavallotti/octo/commit/a6f3d5c13062ad51d83be796d1c43b8a5fe1f8cd))
* **samples:** add a RAG pipeline sample with an answering agent ([e7b4098](https://github.com/juancavallotti/octo/commit/e7b4098c8b9b019744f1bef106f8b414c4e79f32))


### Bug Fixes

* **ai:** give ai-embed its own icon ([cbb2eb6](https://github.com/juancavallotti/octo/commit/cbb2eb67a047294d9800f220fe0a700639adcb10))
* **deploy:** publish Cloud Build's private images under the -paas names ([88454c3](https://github.com/juancavallotti/octo/commit/88454c32584876cbab20fa4b6284d487a8a1dc36))
* **deploy:** publish Cloud Build's private images under the -paas names ([d6e28ec](https://github.com/juancavallotti/octo/commit/d6e28ec135f1dea25c45a94ff53018830a0efc35))
* **mcp:** advertise Octo's icon in the initialize handshake ([a0d82ed](https://github.com/juancavallotti/octo/commit/a0d82edfcfcdec4c40edfd177ef52922858125c2))
* **mcp:** advertise Octo's icon in the initialize handshake ([f6ce709](https://github.com/juancavallotti/octo/commit/f6ce70982b7e5db9695654c9a76c40695d85298f))
* **mcp:** allow partial serverInfo overrides in handler options ([111bd2d](https://github.com/juancavallotti/octo/commit/111bd2dcd6bea4086f32bdc23eb0946b666327a3))
* **pinecone:** give it its own palette group and brand icon ([b2d68e7](https://github.com/juancavallotti/octo/commit/b2d68e7a9228395a16e97efce1e8ae7805c7f0f8))


### Documentation

* **ai:** distinguish connector instances from connector types ([3d0a934](https://github.com/juancavallotti/octo/commit/3d0a934c1e7946984f9288620cb02009f77a2fd6))
* **ai:** document ai-embed ([69cc4fc](https://github.com/juancavallotti/octo/commit/69cc4fc3cd3dfe92e11d2fc9be6e97a2d71fa382))
* **guides:** document the RAG pipeline ([e51845b](https://github.com/juancavallotti/octo/commit/e51845b457a40ebf2ba4838ced64b26353a3d956))
* **pinecone:** add connector reference page ([faa0a05](https://github.com/juancavallotti/octo/commit/faa0a0504f9053f6af221370c0661f84d5abdbc3))

## [0.6.1](https://github.com/juancavallotti/octo/compare/v0.6.0...v0.6.1) (2026-07-29)


### Features

* **deploy:** support a separate domain for per-integration subdomains ([d820c33](https://github.com/juancavallotti/octo/commit/d820c3351c5dad85476ad6e181ede9a5114e1ff0))
* **deploy:** support a separate domain for per-integration subdomains ([fae630d](https://github.com/juancavallotti/octo/commit/fae630db447b460daa73e87c728eacf27511e88a))
* **release:** publish the PaaS images publicly on Docker Hub ([7a0ca28](https://github.com/juancavallotti/octo/commit/7a0ca281d8d03b4e97ad6946e1433ceb7100abe5))
* **release:** publish the PaaS images publicly on Docker Hub ([7640bff](https://github.com/juancavallotti/octo/commit/7640bff79aa29a3c809784cfdafec3cc76d0823c))
* **runtime:** derive default flow workers from GOMAXPROCS ([4f57a61](https://github.com/juancavallotti/octo/commit/4f57a6163bed2a53020e3d2e368eb12c5b7e3cb2)), closes [#197](https://github.com/juancavallotti/octo/issues/197)


### Bug Fixes

* address CodeRabbit review on the runtime quick-wins PR ([0cc5ab3](https://github.com/juancavallotti/octo/commit/0cc5ab34a782042ce1833d37e380fb83aae88cf6))
* **build:** restore repo-root context for the runtime image build ([ac255b9](https://github.com/juancavallotti/octo/commit/ac255b90b66ea484b42e208d50fd582080d8066c))
* **database:** default the connection pool instead of falling through to Go's built-in of 2 ([0760392](https://github.com/juancavallotti/octo/commit/076039298db37b34e59e92ee7fdef7aac636daff)), closes [#190](https://github.com/juancavallotti/octo/issues/190)
* **deploy:** correct wildcard-cert docs (CodeRabbit review) ([a564c2b](https://github.com/juancavallotti/octo/commit/a564c2be670d8767bc26be2af38dbfa65cbabba4))
* **deploy:** plumb apps_domain through Cloud Build's automatic deploy ([6c6edc3](https://github.com/juancavallotti/octo/commit/6c6edc3fbb97b659571defef7e3b00dec7b24367))
* **orchestrator:** make per-integration Ingress class/annotations/TLS configurable ([6f949ce](https://github.com/juancavallotti/octo/commit/6f949ceb8f69c4a4d936de8858df62b242d9bc18))
* **orchestrator:** make per-integration Ingress class/annotations/TLS configurable ([c0415f1](https://github.com/juancavallotti/octo/commit/c0415f1d7959e268420a5313797527ca26c57044)), closes [#201](https://github.com/juancavallotti/octo/issues/201)


### Performance

* **core:** switch the event bus to copy-on-write ([1e6e213](https://github.com/juancavallotti/octo/commit/1e6e21339dd31aad244a4a923514e177148475c8)), closes [#205](https://github.com/juancavallotti/octo/issues/205)

## [0.6.0](https://github.com/juancavallotti/octo/compare/v0.5.0...v0.6.0) (2026-07-26)


### ⚠ BREAKING CHANGES

* **observability:** core.BlockEvents drops AddAsync, AsyncBlockListener, Dropped and Stop. The octo_block_events_dropped_total metric is removed.

### Features

* **editor:** label a composite's slot when it is not the block's body ([af64ff5](https://github.com/juancavallotti/octo/commit/af64ff5b450ee2543c2aeb73c13395352d5ef44b))
* **engine:** let a block take over a flow and continue it on borrowed workers ([27ed139](https://github.com/juancavallotti/octo/commit/27ed1390d59f6ec325c21f02c53f099de70bc976))
* **engine:** split and aggregate blocks ([#178](https://github.com/juancavallotti/octo/issues/178), [#179](https://github.com/juancavallotti/octo/issues/179)) ([5f3e001](https://github.com/juancavallotti/octo/commit/5f3e0014a8cf9f8a14563ad3b28cbe38b25249fc))


### Bug Fixes

* **core:** contain a panicking block listener instead of propagating it ([912e011](https://github.com/juancavallotti/octo/commit/912e011ad2d2c460ca1d46337e6973eaaa5e91a4))
* **engine:** deliver a completed group outside the fold stripe ([85f5fbc](https://github.com/juancavallotti/octo/commit/85f5fbc026e6022e891ac604690d46d647efa3fb))
* **engine:** make the aggregate's group index a real ledger ([5c87418](https://github.com/juancavallotti/octo/commit/5c87418b955477f4a63f55ca3204d2fd800c770e))
* **observability:** deliver block events inline, not through a queue ([c314462](https://github.com/juancavallotti/octo/commit/c31446221857bbff9db5c0376167147bc0931bc7))
* **runtime:** finish the shutdown even when the source fails to stop ([b1a2b69](https://github.com/juancavallotti/octo/commit/b1a2b69620e80e43f99c8e97ff4f0504dd4de5bf))


### Performance

* **observability:** cache the collectors a watched block resolves to ([374c0a3](https://github.com/juancavallotti/octo/commit/374c0a3d551a888b027a7b195dbd437f7fb9bd4d))


### Documentation

* block events are inline and filtered at the source ([c3c1071](https://github.com/juancavallotti/octo/commit/c3c107182be216f9a4c8f1c7ee38686ca9e12f9c))

## [0.5.0](https://github.com/juancavallotti/octo/compare/v0.4.3...v0.5.0) (2026-07-26)


### ⚠ BREAKING CHANGES

* **config:** ${NAME} substitution now applies to every value in a config document, not only to `settings` values. A reference in a position that was previously left alone — a block `condition`, a flow `name`, an `ai-agent` `prompt` — is now resolved, and one naming a variable that is not declared under `env:` fails the load instead of surviving as literal text. The `env:` and `resources:` sections are read to build the environment before substitution runs, so they stay literal. The undeclared-reference error is no longer worded as being about settings.

### Features

* **core:** add the block event dispatcher ([cd56ff8](https://github.com/juancavallotti/octo/commit/cd56ff86a151c94e93b205bf2563d533b4023b44))
* **editor,mcp:** catalogue the CEL extension libraries ([f4afd55](https://github.com/juancavallotti/octo/commit/f4afd55a98110fef24d203b537153582a61898b3))
* **engine:** carry a flow's duration and failing block on its terminal event ([50799b6](https://github.com/juancavallotti/octo/commit/50799b6b21c6939b3e7ffa5b90cf63fb0ac25c57))
* **engine:** emit pre/post-invoke around every block ([6ce3237](https://github.com/juancavallotti/octo/commit/6ce323707639166815ff9c41e6112bfdc6824079))
* **engine:** mint each block's flow path at build time ([068e2ab](https://github.com/juancavallotti/octo/commit/068e2ab0b4bffa9a58feae4d64088f3c5542c372))
* **expr:** enable cel-go's strings, lists, encoders, math, comprehensions, sets, and regex libraries ([fb6360f](https://github.com/juancavallotti/octo/commit/fb6360f442e093b26ba6bb29acabacac1ebc11bd))
* **expr:** enable the cel-go utility extension libraries ([d636df1](https://github.com/juancavallotti/octo/commit/d636df13da2fee8d87a325104a31e1dc2df10f79)), closes [#174](https://github.com/juancavallotti/octo/issues/174)
* native health probes and Prometheus metrics ([5ebfc4d](https://github.com/juancavallotti/octo/commit/5ebfc4db4e1edeea3e2885f80a5bdb23fdd01766))
* **observability:** expose per-block metrics for addressed blocks ([1fc0580](https://github.com/juancavallotti/octo/commit/1fc05809395bf8328b33ca4362c877961745e0c4))
* **observability:** expose per-flow prometheus metrics ([9902fca](https://github.com/juancavallotti/octo/commit/9902fca2f7c15d38ea13a977c5a6e5dc2fb068b1))
* **observability:** serve liveness and readiness probes on an admin port ([934e1aa](https://github.com/juancavallotti/octo/commit/934e1aa2c68539ab7a68ae219956eef09977ebc8))
* **orchestrator:** give runtime deployments liveness and readiness probes ([720ebea](https://github.com/juancavallotti/octo/commit/720ebeaa59fa9423eb93aaa138244d762cadf357))
* **runtime:** pre/post-invoke block events, addressed by flow path ([cbcd4c8](https://github.com/juancavallotti/octo/commit/cbcd4c8fb83690667dffcdae5c01afcb45b6116f))
* **runtime:** wire block events into the service ([162a046](https://github.com/juancavallotti/octo/commit/162a046584f8dd8e224efc0ad26d087871cf9771))
* **samples:** add cel-extensions, a no-foreach normalization flow ([30e8a18](https://github.com/juancavallotti/octo/commit/30e8a18fd063432eb36fb9a3b92d1e52921d38a7))
* **services:** add a hosted-service facet for process-lifetime runtime services ([366070b](https://github.com/juancavallotti/octo/commit/366070bad408c721859a42de31aa8a33b05b1c89))
* **types:** add Message.Scoped and MutableBody for copy-on-write bodies ([a04b32b](https://github.com/juancavallotti/octo/commit/a04b32b94e857ec572f3a06e5bac456c04421e00))
* **types:** add the block invoke event payload ([c614981](https://github.com/juancavallotti/octo/commit/c614981ade10f954215f45c2fd473bd524fbdb79))


### Bug Fixes

* address CodeRabbit review on the observability PR ([4907d51](https://github.com/juancavallotti/octo/commit/4907d51bd7485c0a9de6778dfc4171bce3836c41))
* **config:** substitute ${NAME} before decode, in every value ([8dcc4db](https://github.com/juancavallotti/octo/commit/8dcc4dbfe597ec79807a30247e63cde2cb928044)), closes [#168](https://github.com/juancavallotti/octo/issues/168)
* **editor,mcp:** resolve namespaces by own property, and list every optional and bit function ([8869dbe](https://github.com/juancavallotti/octo/commit/8869dbe170fc844adcfe569a71a1aed90536fab4))
* **engine:** measure a block's duration without its pre-invoke listeners ([b9a2bc1](https://github.com/juancavallotti/octo/commit/b9a2bc1400306179217a0c071418a1fbdb7365d0))
* **expr:** give template {{ }} spans the registered CEL functions ([d4d9140](https://github.com/juancavallotti/octo/commit/d4d9140fb46e2e1106b63c539a1ef48a938a9f1f)), closes [#170](https://github.com/juancavallotti/octo/issues/170)
* five runtime bugs found by the performance lab ([#167](https://github.com/juancavallotti/octo/issues/167)–[#171](https://github.com/juancavallotti/octo/issues/171)) ([da926d8](https://github.com/juancavallotti/octo/commit/da926d80184d07fbdc1125fdc5cc5e2affc129f3))
* **httpclient:** pool outbound connections instead of dialling per request ([e8ceb4f](https://github.com/juancavallotti/octo/commit/e8ceb4f1f38a2d7b8a198454f62848e95d0c4ca0)), closes [#167](https://github.com/juancavallotti/octo/issues/167)
* **http:** exit zero on a clean SIGTERM shutdown ([9c8d7f7](https://github.com/juancavallotti/octo/commit/9c8d7f7726271d29ed71a0d39527d0f93b917a4f)), closes [#171](https://github.com/juancavallotti/octo/issues/171)
* **http:** hold Stop open until the accept loop releases the port ([d8cefd8](https://github.com/juancavallotti/octo/commit/d8cefd8a9c12eecde53d6a1a1593dedde9e45a72))
* **mcp:** file reverse under both the strings and lists libraries ([7c19a50](https://github.com/juancavallotti/octo/commit/7c19a506b3cf89f653a3f84ff76d1b3669973262))
* **observability:** bind before metric subscriptions ([82ec92a](https://github.com/juancavallotti/octo/commit/82ec92a3b6f24314617f13076319f48fd3d38847))
* **resources:** decide resource containment with filepath.Rel ([2d6185c](https://github.com/juancavallotti/octo/commit/2d6185c14daa59a3e63683e53946ffc403caa436))
* **resources:** refuse a resource id that leaves the root by symlink ([d2e6f26](https://github.com/juancavallotti/octo/commit/d2e6f26ab6365dcf73fc54e8bb833fb4b7889d54))
* **resources:** resolve template resources under a relative --config ([9f801d2](https://github.com/juancavallotti/octo/commit/9f801d2523e74e85daf1bd8c3f6c5e2ff044a973)), closes [#169](https://github.com/juancavallotti/octo/issues/169)
* **samples,docs:** carry money in integer cents instead of rounding doubles ([8159d97](https://github.com/juancavallotti/octo/commit/8159d97de159230191f3ceedd8c5099f7a37b43f))
* **types:** bound the body walk so a cycle cannot overflow the stack ([27af9a1](https://github.com/juancavallotti/octo/commit/27af9a163730dc55ee7c8df27ee28d14d14c956d))
* **types:** track residual body aliasing apart from pending copy-on-write ([bdaddc9](https://github.com/juancavallotti/octo/commit/bdaddc972ef8fde2aadd4d050a530e171e37c765))


### Performance

* **engine:** map foreach iterations over a shared body ([aebe38b](https://github.com/juancavallotti/octo/commit/aebe38b8f32c852cd2ecebffa748c2255910167a)), closes [#166](https://github.com/juancavallotti/octo/issues/166)
* **engine:** run enrich scopes over a shared body ([bffb271](https://github.com/juancavallotti/octo/commit/bffb27169fcc085a28266eed090d5e69e58bfe16))
* make foreach map mode linear in the collection size ([dd065f8](https://github.com/juancavallotti/octo/commit/dd065f8a0f602c5a847e5f28cb67fbf155200be6))
* **types:** deep-copy message bodies structurally instead of through JSON ([32cc61e](https://github.com/juancavallotti/octo/commit/32cc61e1047060ae655d310dc10b80516d7fa6b3))


### Refactoring

* **core:** extract the block-path grammar into core ([4027f90](https://github.com/juancavallotti/octo/commit/4027f900b8317e18814ce1149bf9265e5dc93eff))
* **types:** drop the write-only body aliasing flag ([bf58325](https://github.com/juancavallotti/octo/commit/bf58325b2067124fc6fab352ce3e5f2e7ded1ea8))
* **types:** extract the body deep-copy out of Message.Clone ([4f67aa7](https://github.com/juancavallotti/octo/commit/4f67aa7db1771a22bf8c2435e134b26044430aaf))


### Documentation

* add the extending section ([ad97578](https://github.com/juancavallotti/octo/commit/ad97578c220258065c300f98d4b747963b894578))
* align observability and extension docs ([bc2e734](https://github.com/juancavallotti/octo/commit/bc2e7346986fa1a136e4a8744c2bde2694a066d9))
* **cel:** add the extension libraries reference ([25501c1](https://github.com/juancavallotti/octo/commit/25501c1cfddc4fbe042325945e48f6b00e515410))
* declare FLOW_WORKERS in the substitution example ([a013212](https://github.com/juancavallotti/octo/commit/a013212e2e3a0d5d1b340c73191e7ae6b1122a92))
* describe message scoping alongside cloning ([f45c1ba](https://github.com/juancavallotti/octo/commit/f45c1bab834302a46b2ccde2d101492af84d7eea))
* document block invoke events ([533f629](https://github.com/juancavallotti/octo/commit/533f629d72d112bdfdad84e0c0988a79cfbc69d7))
* document the admin port, probes, and metrics ([de865bf](https://github.com/juancavallotti/octo/commit/de865bf7a109bcf75a471901dc0a5bc6bf49e232))
* finish the clone-to-scope pass over the block references ([0cc993b](https://github.com/juancavallotti/octo/commit/0cc993befbe1dfdc76c42d3d19d2d3d4a6faccc7))
* **http:** bound what the pool section promises about reuse ([2da7842](https://github.com/juancavallotti/octo/commit/2da7842720171bdd34d85792624ab5d976e655ef))
* sharpen the wording on body scoping and cycle handling ([6993790](https://github.com/juancavallotti/octo/commit/6993790247657d3a96a3b9c617dce803016e5544))
* state the runtime extension points ([9f3c2eb](https://github.com/juancavallotti/octo/commit/9f3c2eb5264b4c11fa468923bb448ee770077e53))

## [0.4.3](https://github.com/juancavallotti/octo/compare/v0.4.2...v0.4.3) (2026-07-19)


### Features

* **cli:** octo invoke --content-type for raw (non-JSON) bodies ([0c97d1a](https://github.com/juancavallotti/octo/commit/0c97d1ad8c459d44ff692b377c4c23be91dbc6e0)), closes [#142](https://github.com/juancavallotti/octo/issues/142)
* **editor:** default a cron flow's run to its source payload ([4729cb3](https://github.com/juancavallotti/octo/commit/4729cb3c04fd762353897011c0c9b266674aba2d))
* **editor:** offer a cron source's payload as a ready-made test input ([37f0700](https://github.com/juancavallotti/octo/commit/37f0700ee4e101cdd6fa384a868c5a161d806b60)), closes [#143](https://github.com/juancavallotti/octo/issues/143)


### Bug Fixes

* **dolphin:** --env-file must beat an exported shell variable ([7c88663](https://github.com/juancavallotti/octo/commit/7c886636c4a1a5a85e9ede5e1de20f45cabac671)), closes [#162](https://github.com/juancavallotti/octo/issues/162)
* **editor:** give spy records unique keys across runs ([392acb5](https://github.com/juancavallotti/octo/commit/392acb5f2185853beb4b52c29fbf5183865948e8))

## [0.4.2](https://github.com/juancavallotti/octo/compare/v0.4.1...v0.4.2) (2026-07-14)


### Features

* **cli:** make the octo CLI go-installable ([fde2e4a](https://github.com/juancavallotti/octo/commit/fde2e4ac67402240fb2ff1e0c149d4803346a41a))
* **cli:** make the octo CLI go-installable ([e807f8d](https://github.com/juancavallotti/octo/commit/e807f8d22b2b160038f9f69ed2e4510a7b45736a))
* **cli:** report a uniform outcome envelope from octo invoke ([20cdbce](https://github.com/juancavallotti/octo/commit/20cdbce83c7d91d389bb23ad97e56119950a9651))
* **cli:** write the invoke envelope to a file ([9a72d44](https://github.com/juancavallotti/octo/commit/9a72d44e569428302bb529352e967437ad456a56))
* **dolphin:** a test runner for octo flows ([3fbded2](https://github.com/juancavallotti/octo/commit/3fbded2ae563301c4ef22e7188300d09025aa823))
* **dolphin:** assert on the result and on what the spies saw ([3213f49](https://github.com/juancavallotti/octo/commit/3213f49775bbfdc7afb5b52f64da1e4476956be3))
* **dolphin:** bootstrap the dolphin CLI ([3b299f4](https://github.com/juancavallotti/octo/commit/3b299f45a3f7e091e7f5a55e3964bb4665b41688))
* **dolphin:** console and JUnit XML reports ([cdb138d](https://github.com/juancavallotti/octo/commit/cdb138df28aa3451232ff0750ce14cab74f112e1))
* **dolphin:** discover suites and pair them with their flows ([6076ccd](https://github.com/juancavallotti/octo/commit/6076ccd772dc4d97375c1c178aebb3e7f668c521))
* **dolphin:** give a suite its own environment ([dca08f1](https://github.com/juancavallotti/octo/commit/dca08f15dc91529c7a2f32e368f4e4e0b6495c2c))
* **dolphin:** print the test-file schema ([0b9ecf7](https://github.com/juancavallotti/octo/commit/0b9ecf7bec0b46fb592d2d6e67aa3b140677ef41))
* **dolphin:** read octo's outcome from a file, not stdout ([0088498](https://github.com/juancavallotti/octo/commit/0088498bd4bffe01ddfd910a2ab20b1f9069a65a))
* **dolphin:** run the cases against octo ([530dad3](https://github.com/juancavallotti/octo/commit/530dad3d2e48d496dc7a99fb9004473341a5eda3))
* **dolphin:** the test file format ([d56d6a7](https://github.com/juancavallotti/octo/commit/d56d6a707da4bf0b4c4a62d2a46bbcb013642254))


### Bug Fixes

* **dolphin:** say what a failed assertion was judged against ([36dd26e](https://github.com/juancavallotti/octo/commit/36dd26e02db3636abc750a549f321d9e0b1cf0c6))
* **runtime:** keep a non-scalar env value a string ([8eda3a4](https://github.com/juancavallotti/octo/commit/8eda3a49861cf5c3388c956af06d956d67b6b8f2))
* **runtime:** skip *_test.yaml when loading a config directory ([ff09d80](https://github.com/juancavallotti/octo/commit/ff09d8027b2d7bead4e5105e1f603ad9ddc3c0d2))


### Refactoring

* **cli:** share the schema formatter between the CLIs ([f498a52](https://github.com/juancavallotti/octo/commit/f498a5272fc05ecd8a5a5f7c46adb8dda74c2afc))


### Documentation

* **deploy:** ship integrations as self-contained runtime images ([7fb94e3](https://github.com/juancavallotti/octo/commit/7fb94e33a67bc54c1c8b99aa69920d91ebb129d9))
* document `go install` and drop the Go workspace framing ([1ecfefc](https://github.com/juancavallotti/octo/commit/1ecfefc2820d4699fa65c444b2b68f162165c685))
* document the dolphin test runner ([f7e40d2](https://github.com/juancavallotti/octo/commit/f7e40d2b6e2c81f49c1602ee051b7eb6c10656aa))
* give every card an icon ([37afa46](https://github.com/juancavallotti/octo/commit/37afa461687afc1c2ffe295c57034097907ab55d))
* lead the home page with why Octo exists ([3a767b1](https://github.com/juancavallotti/octo/commit/3a767b10b5de52060aef62d74a16050f443ae33a))
* self-hosted deploy guide, card icons, and a home page that says why ([8d79bd3](https://github.com/juancavallotti/octo/commit/8d79bd31f9340ad2361b69101c231636b9258805))
* testing flows with dolphin ([57a5252](https://github.com/juancavallotti/octo/commit/57a52525dfe27609fe31c33ec77cfa6d6901b0d6))

## [0.4.1](https://github.com/juancavallotti/octo/compare/v0.4.0...v0.4.1) (2026-07-12)


### Features

* **database:** accept the password as a separate setting ([5c24d2d](https://github.com/juancavallotti/octo/commit/5c24d2d85d147ced62a890d958b2e8f11b1f40a4)), closes [#119](https://github.com/juancavallotti/octo/issues/119)
* **foreach:** add a map mode that collects each iteration's body ([be9d983](https://github.com/juancavallotti/octo/commit/be9d98386256ac347ab0b9e3d13aec4568ec9464)), closes [#129](https://github.com/juancavallotti/octo/issues/129)
* **notion:** capture the verification token in memory ([bf15b89](https://github.com/juancavallotti/octo/commit/bf15b89d15aafdeefd4faca28cf6a3465ef8b59b)), closes [#154](https://github.com/juancavallotti/octo/issues/154)
* **schema:** publish each composite's addressable branches ([7888655](https://github.com/juancavallotti/octo/commit/788865582617c139a8a9dae4e9910acd65146aa7)), closes [#153](https://github.com/juancavallotti/octo/issues/153)


### Bug Fixes

* **expr:** source payloads see the registered CEL extensions ([158c9dd](https://github.com/juancavallotti/octo/commit/158c9dd661bf7faf455893c113563141d24db34d)), closes [#132](https://github.com/juancavallotti/octo/issues/132)
* **notion:** bootstrap a webhook subscription without a token ([9a516cd](https://github.com/juancavallotti/octo/commit/9a516cd4ddd7ebdeeac5791c4833124a92a2a18a)), closes [#154](https://github.com/juancavallotti/octo/issues/154)


### Refactoring

* **core:** thread the resource loader into source construction ([9243fe5](https://github.com/juancavallotti/octo/commit/9243fe5c5a9917e7c062626bda820903ad8c4df9))


### Documentation

* **mcp:** point invoke_flow at getSchema for branch names ([33db20e](https://github.com/juancavallotti/octo/commit/33db20eafb0f28c1577e6bd84e2f0376bc6d55e2)), closes [#153](https://github.com/juancavallotti/octo/issues/153)

## [0.4.0](https://github.com/juancavallotti/octo/compare/v0.3.8...v0.4.0) (2026-07-11)


### ⚠ BREAKING CHANGES

* **cli:** `octo invoke` prints the result message ({event_id, variables, body}) instead of the bare result body. A caller that consumed stdout as the body — piping into `jq '.field'`, or parsing the MCP invoke_flow `output` — reads `.body` of the envelope instead.

### Features

* **cli:** --run-debug-config, a debugging run in one file ([975775d](https://github.com/juancavallotti/octo/commit/975775d844193062489017e37fe2de0f4d649316))
* **cli:** --spies and --mocks, and the debug output envelope ([5c18749](https://github.com/juancavallotti/octo/commit/5c187499d9fb1721fd47dea4f80a43d8bf83347b))
* **cli:** invoke prints the whole result message ([ada7a5d](https://github.com/juancavallotti/octo/commit/ada7a5d1fe2718e9793eebf4a66e2209b4c70022))
* **cli:** print the debug-config schema ([2bc57eb](https://github.com/juancavallotti/octo/commit/2bc57ebfc160656dce8561a4abdcb11f284101ba))
* **core:** mock spec and the engine's mock block ([aec395e](https://github.com/juancavallotti/octo/commit/aec395ed22aa453e19be68a874d400b7f85eb930))
* **core:** spy collector and the engine's spy block ([a16482e](https://github.com/juancavallotti/octo/commit/a16482e41d518b911104a03965e183d1aa2afbdc))
* **editor:** derive durable block addresses for mocks and spies ([0fdce98](https://github.com/juancavallotti/octo/commit/0fdce98864da5de7b868a845f37dc910620d1006))
* **editor:** mock and watch a block from the canvas ([919fd86](https://github.com/juancavallotti/octo/commit/919fd868fb2299b900e35ec80ad485118598b1e6))
* **editor:** model mocks and spies in the editor meta file ([ef53e80](https://github.com/juancavallotti/octo/commit/ef53e803fc7ef24be8a7ae1fea35ba95d6d5e714))
* **editor:** run flows under the mocks and spies the canvas holds ([9c2437a](https://github.com/juancavallotti/octo/commit/9c2437ad56d881dfeca4c99b5e4e167576c018f8))
* **mcp:** edit one flow without rewriting the whole integration ([97eb552](https://github.com/juancavallotti/octo/commit/97eb552afe7011cb31a7f58c58d448ddf9ef60bf))
* **mcp:** invoke_flow can place spies and mocks ([17df8bf](https://github.com/juancavallotti/octo/commit/17df8bf5ee8fd1df48d0033ff18f4713999e1d87))
* mocks and spies in the editor and MCP, and flow-level CRUD ([64922a3](https://github.com/juancavallotti/octo/commit/64922a3c881ef35259c67879e5cacd5b2751fd05))
* **run-host:** carry spies and mocks through invoke ([2562e68](https://github.com/juancavallotti/octo/commit/2562e688531e2acf2888db2901fd87326e6a2503))
* **runtime:** inject mocks in place of addressed blocks ([dd178b9](https://github.com/juancavallotti/octo/commit/dd178b99dbd2a2f84e4a20a1b652b0a07e09efeb))
* **runtime:** inject spies at addressed blocks ([6d5f442](https://github.com/juancavallotti/octo/commit/6d5f4425cfaf22f20a847e98af82ac023b5eeb56))
* spies and mocks for octo invoke ([c226c79](https://github.com/juancavallotti/octo/commit/c226c79a563ab21e1dba984c833fcca680da1f98))


### Bug Fixes

* **mcp:** a deleted flow takes its doc comment with it ([da50c4f](https://github.com/juancavallotti/octo/commit/da50c4fe3c9506b7f50e9cd8c1080f63f21fbad8))
* **mcp:** validate against the runtime's catalogue, not an empty fallback ([b0c35c3](https://github.com/juancavallotti/octo/commit/b0c35c3f42da88bcb8f5f1871efbfd41235da8ab))


### Refactoring

* **cli:** split main.go into one file per command ([56c66fb](https://github.com/juancavallotti/octo/commit/56c66fb3edc671dff9d3ca33bf705619795546d1))
* **runtime:** extract the shared block-address resolver ([3f02699](https://github.com/juancavallotti/octo/commit/3f0269960f70c4ce6cf6b80fbdb5ee9219bc2f75))


### Documentation

* mocks and spies in the editor and MCP ([f355be0](https://github.com/juancavallotti/octo/commit/f355be0d1c52407e186b164c7c03b6dbdd19a410))
* shoot the mock form, the spy badge and the spy records ([4a058e7](https://github.com/juancavallotti/octo/commit/4a058e7295cdd3cc61fddeeea9c4a0ea34992433))
* spies, mocks, and the debug seam ([02eed50](https://github.com/juancavallotti/octo/commit/02eed5001e7b5ce89bc306752ae345ede2d9e69b))
* stop for approval before each commit ([196b87a](https://github.com/juancavallotti/octo/commit/196b87a6a251f5c8305721346acb74c720981b8c))

## [0.3.8](https://github.com/juancavallotti/octo/compare/v0.3.7...v0.3.8) (2026-07-11)


### Features

* **ci:** publish CLI binaries and a runtime-only image on release ([fdeac0c](https://github.com/juancavallotti/octo/commit/fdeac0ced088aa3eb80d37fa70a50af08002a291))
* **ci:** release the CLI for macOS/Linux/Windows and a runtime-only Docker image ([67d537a](https://github.com/juancavallotti/octo/commit/67d537ab6ad23a2fcb2b450b82c2425cd754d8d7))
* **cli:** add invoke --break-at with a JSON envelope ([04ae5fc](https://github.com/juancavallotti/octo/commit/04ae5fc0efb48f9fad3e1f17407d845fef633ee6))
* **core:** add the Breakpoint collector ([65ffa95](https://github.com/juancavallotti/octo/commit/65ffa95afc4a305ae0311aa97a8ebb74a5f409e9))
* **editor:** derive breakpoint addresses from the document ([8dda8b6](https://github.com/juancavallotti/octo/commit/8dda8b68fa7b71283e3f3bf7a3df5e5d148a79c3))
* **editor:** editor-meta capability backed by .octo/editor-meta.json ([fe5b0f5](https://github.com/juancavallotti/octo/commit/fe5b0f516a639b1a1992783932a0d94f23a3db74))
* **editor:** flow-run results and console tabs ([7bbbbe8](https://github.com/juancavallotti/octo/commit/7bbbbe8097a27d79c0050107ce08ecc95ec3dd75))
* **editor:** one-shot flow invoke on the run transport ([2e5bd11](https://github.com/juancavallotti/octo/commit/2e5bd11016181459732ea28cb7b3ed1d822aa426))
* **editor:** run a flow from its card ([8e33ab3](https://github.com/juancavallotti/octo/commit/8e33ab3fdb645c4e0606d565725110d7dc8af099))
* **editor:** run flows, and run them to a breakpoint ([f47bcf0](https://github.com/juancavallotti/octo/commit/f47bcf0991ba3c9e15ca78ff8aff2e405ed49679))
* **editor:** run to a breakpoint from a block ([ca4c015](https://github.com/juancavallotti/octo/commit/ca4c01536493c7a2d9247d8bbabff701f0c2fc02))
* **engine:** add the implicit breakpoint composite ([8247634](https://github.com/juancavallotti/octo/commit/824763419504850a66ce9ebe4ae7ddacda68362c))
* **run-host:** expose break-at, vars and log level on invoke ([24e6e53](https://github.com/juancavallotti/octo/commit/24e6e534146f7e663bedda724a1fc030ee0e78a7))
* **runtime:** add WithBreakpoint to the invoke-mode service ([6f625c1](https://github.com/juancavallotti/octo/commit/6f625c19fcd08bfdab051c23a776b3a756803ea4))
* **runtime:** breakpoints — inspect a message mid-flow with invoke --break-at ([dd5334c](https://github.com/juancavallotti/octo/commit/dd5334cb36131be0db193d496a4543534647a325))
* **runtime:** pass variables to an invoked flow ([9b6b382](https://github.com/juancavallotti/octo/commit/9b6b382c73805bbc72827335eee8ac3384a9d568))
* **runtime:** resolve a breakpoint address into a flow config ([5085743](https://github.com/juancavallotti/octo/commit/5085743524b81c2b1dc8f3a269662fc98b91296c))


### Bug Fixes

* **docs:** render the CLI version from the release-please constant ([8db6392](https://github.com/juancavallotti/octo/commit/8db6392bb4e5b540cb56afacfdb8eea3014cb786)), closes [#139](https://github.com/juancavallotti/octo/issues/139)
* **editor:** typecheck the test suite ([f724dc8](https://github.com/juancavallotti/octo/commit/f724dc860421974b51429599ecbc37d11b255dde))
* **engine:** bubble a fork branch stop out to the parent message ([76a3ca1](https://github.com/juancavallotti/octo/commit/76a3ca1a58190f6d816fa20bde87a1ea93f28aa2))
* **engine:** do not cache a body whose flow requested stop ([c3f8099](https://github.com/juancavallotti/octo/commit/c3f80999d79eb2ff31d62a31b7f9c75da1a66e9f))
* **engine:** halt the ai-agent loop when a tool branch requests stop ([bf118df](https://github.com/juancavallotti/octo/commit/bf118df80c2cdf379ff8b3f1dc800c83de5b020f))
* **engine:** propagate an enrich body stop to the outer flow ([043c912](https://github.com/juancavallotti/octo/commit/043c9122df7e0b68067fec5dcf90a240a979d2d5))
* **standalone:** inject runtime schema into the /preview screenshot route ([3efe8f1](https://github.com/juancavallotti/octo/commit/3efe8f1036c76205789b11379a8ef9e0082ec04c))
* **standalone:** populate runtime schema in the /preview screenshot route ([1ce47c3](https://github.com/juancavallotti/octo/commit/1ce47c3b034a7bd98ecbc7d2486b74a56b8ad7db))


### Refactoring

* **editor:** make validation issues structured ([eae12b1](https://github.com/juancavallotti/octo/commit/eae12b14b76fc7b4fd5c335976f9f6587d05643b))


### Documentation

* document invoke --break-at and block addressing ([128bac4](https://github.com/juancavallotti/octo/commit/128bac4780a0ecebc9f961152eb02e6af6c9d648))
* document the CLI downloads and the runtime Docker image ([d31e8cd](https://github.com/juancavallotti/octo/commit/d31e8cd4531d0cc6b1eff16e335b4742e606a0f8))
* **editor:** document running and debugging flows ([f29e58d](https://github.com/juancavallotti/octo/commit/f29e58d8137446e6d2282d8c3071bbe7b27cc290))

## [0.3.7](https://github.com/juancavallotti/octo/compare/v0.3.6...v0.3.7) (2026-07-11)


### Features

* **docs:** bootstrapped docs by using fumadocs framework ([e7298e0](https://github.com/juancavallotti/octo/commit/e7298e07db7e9f70303a2c8ba2618156b17a9e81))
* **http-client:** retry 429 responses honoring Retry-After ([c73dd2f](https://github.com/juancavallotti/octo/commit/c73dd2f06796362e4cd43751ee3c38c990737fa4))
* **http:** global CORS + http-client 429 retry ([7b2da93](https://github.com/juancavallotti/octo/commit/7b2da930ed0f0d56389d9fc86ccc6510a2d07abf))
* **http:** global CORS, empty nil-body responses, typed response headers ([b5da294](https://github.com/juancavallotti/octo/commit/b5da294b20b6751bd0c4086f623659b0c0587762))


### Bug Fixes

* **mcp:** align zod on v4 to dedupe the MCP SDK instance ([05302aa](https://github.com/juancavallotti/octo/commit/05302aa0b8dccca7affb8411447622b7efd08b92))


### Documentation

* **concepts:** add Raw Content and Streaming page ([515b21c](https://github.com/juancavallotti/octo/commit/515b21c3380ba1f8ba0e09673696fedee67ca82e))
* rebuild the documentation site on Fumadocs ([1ffff23](https://github.com/juancavallotti/octo/commit/1ffff23b9c2604abc1c92e64b7c3cbce46181ae2))
* **site:** add live-platform screenshots for bus, architecture, sign-in, memory ([5e26183](https://github.com/juancavallotti/octo/commit/5e261831e2770ff52805e8f42c32e385ff300e75))
* **site:** add manual screenshots to platform, editor, and AI pages ([1f45aae](https://github.com/juancavallotti/octo/commit/1f45aaeb4c93c3dc96c7d828033a7dcab222d191))
* **site:** complete platform, deploy, and AI sections ([dbc55bc](https://github.com/juancavallotti/octo/commit/dbc55bc40385a8502f94044eb1d0e14eb47534fd))
* **site:** use the platform favicon ([9843a85](https://github.com/juancavallotti/octo/commit/9843a85e3bf07466a7b423de83cbddbac570b8f1))

## [0.3.6](https://github.com/juancavallotti/octo/compare/v0.3.5...v0.3.6) (2026-07-08)


### Features

* **cli:** add `octo schema` to emit the editor capability schema ([7f3b09a](https://github.com/juancavallotti/octo/commit/7f3b09a498e8ac50db45452fd4bcb22301c23d6f))
* **editor:** add CEL catalog, Prism grammar, and token theming ([42553b7](https://github.com/juancavallotti/octo/commit/42553b738d7bb8f89af91280f25e995e603d00b6))
* **editor:** add the notion connector and blocks to the schema ([34e12c6](https://github.com/juancavallotti/octo/commit/34e12c6e72efd4b59450841a88657f6b2765660e))
* **editor:** CEL autocomplete + highlighting for cel fields ([#125](https://github.com/juancavallotti/octo/issues/125)) ([8cde742](https://github.com/juancavallotti/octo/commit/8cde742a00c713da4275440c5cf85a67c0d36898))
* **editor:** CEL highlighting + autocomplete inside {{ }} templates ([#125](https://github.com/juancavallotti/octo/issues/125)) ([3f3af21](https://github.com/juancavallotti/octo/commit/3f3af21a7f665561d6a479a5dffb09e07aad88cd))
* **editor:** CEL highlighting, autocomplete & tester ([#125](https://github.com/juancavallotti/octo/issues/125)) ([e194c8e](https://github.com/juancavallotti/octo/commit/e194c8ed55e91598d73b2a20b970f76913644c88))
* **editor:** CEL tester enhancements — JSON highlighting, sample/receiver completion, auto-pairing ([#125](https://github.com/juancavallotti/octo/issues/125)) ([cbbed2a](https://github.com/juancavallotti/octo/commit/cbbed2af5f66a2773f8542c1a3d6ff974cde6da9))
* **editor:** CEL tester popup on the settings panel header ([#125](https://github.com/juancavallotti/octo/issues/125)) ([4567f97](https://github.com/juancavallotti/octo/commit/4567f97c74102578fac8ecc9cc703f535e8775c4))
* **editor:** drive capabilities from the runtime-generated schema ([2168c8c](https://github.com/juancavallotti/octo/commit/2168c8ce83803005d8f3a5dc05904374ce2548dc))
* **editor:** plumb one-shot CEL evaluation through the run transport ([6f17d3b](https://github.com/juancavallotti/octo/commit/6f17d3b5199c1f61610024c5e9baf7c32af4733a))
* **mcp:** serve the runtime schema from the binary ([cf60994](https://github.com/juancavallotti/octo/commit/cf60994d86f1cccf9a0d55b1c44fefc279f4488d))
* **notion:** add a block to retrieve page content blocks ([5b09e4c](https://github.com/juancavallotti/octo/commit/5b09e4c78848dc29b5063a667bb302c18cf32226))
* **notion:** add a Notion connector ([2f2844b](https://github.com/juancavallotti/octo/commit/2f2844b0a6935f1fef7312894b3212bd63f2abe4))
* **notion:** add retrieve-page and query-datasource blocks ([153fde9](https://github.com/juancavallotti/octo/commit/153fde9338abacb74ba772b0260485baac1483e4))
* **notion:** add the notion connector core to the runtime ([e2904a0](https://github.com/juancavallotti/octo/commit/e2904a03bcb96e4eb35576bc0c8ae81257611bb7))
* **notion:** add the page-to-markdown transformer block ([c6d7ab3](https://github.com/juancavallotti/octo/commit/c6d7ab3560b32d76f6b0276361a0b9dec782e627))
* **notion:** add webhook verify and event blocks ([447f776](https://github.com/juancavallotti/octo/commit/447f776b67f0755eae024c3dc484a2ff5afbd33f))
* **notion:** query a data source by database id ([c30abb9](https://github.com/juancavallotti/octo/commit/c30abb9a820fc17591eb320a37d11ff890397433))
* **schema:** add block/connector metadata registry in core ([c401e82](https://github.com/juancavallotti/octo/commit/c401e827eac423b0ef0118cdb97a24e8af5ee199))
* **schema:** add the capability-schema generator and octo tag walker ([f6d154d](https://github.com/juancavallotti/octo/commit/f6d154dadd0b56d8944b8f5436b883715f3f8a34))
* **schema:** describe logger, database, and the platform connectors from Go ([f597b60](https://github.com/juancavallotti/octo/commit/f597b60de6ff57e5e0b02cdf1df6a8a1e3267f8a))
* **schema:** describe the control-flow composites from Go ([60052b3](https://github.com/juancavallotti/octo/commit/60052b35e0a7a7039be6b7913c0b86b42b5e2db0))
* **schema:** describe the engine leaf blocks from Go ([2c2fd4f](https://github.com/juancavallotti/octo/commit/2c2fd4fde30716ae0e83efb52210a8c0aad8f808))
* **schema:** describe the http connector and its route source from Go ([2b7d746](https://github.com/juancavallotti/octo/commit/2b7d746d89329971f5c3b6581e58eb5ff3301282))
* **schema:** describe the http-client connector and rest block from Go ([42712d1](https://github.com/juancavallotti/octo/commit/42712d1c8cb4024fbe9b5aa7ebec4cb8610954c6))
* **schema:** describe the if composite via a schema-only meta struct ([61ae007](https://github.com/juancavallotti/octo/commit/61ae00734a05b70ecc1cf6d7ccedae9f815865f5))
* **schema:** describe the LLM connectors, ai-mapping, and jwt-validate from Go ([0f237a7](https://github.com/juancavallotti/octo/commit/0f237a7e1a8b8b0aa5562f37281d805bb5c14b17))
* **schema:** describe the notion connector and its blocks from Go ([a349b22](https://github.com/juancavallotti/octo/commit/a349b222a4b1bcadf912c5819635d4501873865d))
* **schema:** describe the set-payload block from Go ([04fae8f](https://github.com/juancavallotti/octo/commit/04fae8f00dca729bb2a3f739857308f77016f883))
* **schema:** describe the slack connector and its blocks from Go ([c7dedfa](https://github.com/juancavallotti/octo/commit/c7dedfa9d98623ee1f3b79000a67d54b5d9a5c5e))
* **schema:** fill field descriptions from Go doc comments ([683c810](https://github.com/juancavallotti/octo/commit/683c8108566d362cd738634ac8106c2c1644a107))
* **schema:** generate the editor capability schema from the Go runtime ([0cbcfd5](https://github.com/juancavallotti/octo/commit/0cbcfd514d35c1c1598ce69591973a9cd12f26e1))


### Bug Fixes

* **cli:** reword schema comment so it isn't read as a go:generate directive ([d6b9acd](https://github.com/juancavallotti/octo/commit/d6b9acdbe7f7e6e1c8b99771df00f93f4ac8dd72))
* **editor:** keep the selected CEL completion visible and steady during keyboard nav ([c6482f6](https://github.com/juancavallotti/octo/commit/c6482f6cde2d630507aef01642c8f3d2e925b814))
* **editor:** only auto-pair brackets/quotes inside CEL scope ([aca8817](https://github.com/juancavallotti/octo/commit/aca88173dcaec2c587f30cfef533e71f1c4b4cdc))
* **editor:** render CEL completion menu in a portal so overflow can't clip it ([f3cf8a6](https://github.com/juancavallotti/octo/commit/f3cf8a64c820742373004bee015f10e6749d1836))
* **editor:** suppress CEL autocomplete inside string literals ([3c011a7](https://github.com/juancavallotti/octo/commit/3c011a793deafe713b8d3b1ad66affc8ef8a53fd))
* **notion:** normalize the Notion-Version header ([3cb4470](https://github.com/juancavallotti/octo/commit/3cb44706935b6bec2f122184cda144106412dc0d))
* **platform:** inject the runtime capability schema into the editor ([3080c98](https://github.com/juancavallotti/octo/commit/3080c98b6588ad9d9061f1513d4c9d594b1b8cf9))


### Refactoring

* **editor:** ship an empty capability schema, generate the real one ([6df3e5b](https://github.com/juancavallotti/octo/commit/6df3e5b1baf3c8cc4b8ce6bdb3ee6f018a11fab7))


### Documentation

* **notion:** add a sample, mcp example, and connector docs ([efde49e](https://github.com/juancavallotti/octo/commit/efde49ec61d706e104bff09c864e2fcd9f5dff3e))
* **notion:** render page content by fetching its blocks first ([1d74816](https://github.com/juancavallotti/octo/commit/1d74816de22e19fdce952aa7b0455312df88c6a4))

## [0.3.5](https://github.com/juancavallotti/octo/compare/v0.3.4...v0.3.5) (2026-07-06)


### Features

* **engine:** add flow stop primitive for filter blocks ([e2eb7d8](https://github.com/juancavallotti/octo/commit/e2eb7d8eb8522e09d8341b9ac93de2a92222beed))
* **engine:** add generic validate filter block ([4eea906](https://github.com/juancavallotti/octo/commit/4eea906d5c00a433282eea1ef4679b69f4b8589d))
* flow-terminating filters — validate + jwt-validate (MCP-compliant auth) ([8b0946c](https://github.com/juancavallotti/octo/commit/8b0946cc48ef9512e4446dec6a406ad5d56151e2))
* **http:** add jwt-validate filter block with MCP-compliant auth ([e9fe170](https://github.com/juancavallotti/octo/commit/e9fe17001e480907436b61b932e1d392180f2010))

## [0.3.4](https://github.com/juancavallotti/octo/compare/v0.3.3...v0.3.4) (2026-07-05)


### Features

* **http:** default host/port from HTTP_HOST/HTTP_PORT env vars ([e4b7018](https://github.com/juancavallotti/octo/commit/e4b701886f72b9d6e4726306eaddbbdf365673f0))
* **mcp:** add getCelFunctions tool and CEL catalogue ([deb9a3e](https://github.com/juancavallotti/octo/commit/deb9a3eff5f9180af889192f3157a52b2cf4205c))
* **mcp:** serve schema and examples as tools, not just resources ([453e439](https://github.com/juancavallotti/octo/commit/453e439a731f1fd630fdd77cf153fdc24f4f6b8d))
* prod-readiness enhancements (http env defaults, slack raw-body [#104](https://github.com/juancavallotti/octo/issues/104), MCP docs tools) ([f16b2cf](https://github.com/juancavallotti/octo/commit/f16b2cf1902098a9239c25a994fa43d87001cfa4))
* **slack:** make slack-verify-request raw-body aware ([#104](https://github.com/juancavallotti/octo/issues/104)) ([b93776f](https://github.com/juancavallotti/octo/commit/b93776f24b8a2773f2807294a2a37f8f391844b6))

## [0.3.3](https://github.com/juancavallotti/octo/compare/v0.3.2...v0.3.3) (2026-07-05)


### Features

* **mcp:** authenticate /mcp as an OAuth 2.1 resource server ([2b6f5d2](https://github.com/juancavallotti/octo/commit/2b6f5d2e2f600f81b5fcfe86faa6676c23a5b8e2))
* **mcp:** OAuth 2.1 auth for the MCP endpoint ([52c37a4](https://github.com/juancavallotti/octo/commit/52c37a4645ec3df67f50dcf083ad09714fce2cf0))
* **mcp:** serve OAuth protected-resource metadata ([5562aa8](https://github.com/juancavallotti/octo/commit/5562aa812bf26ff77c32f08a84c63ed3e4361fcf))
* **platform:** advertise the MCP endpoint on the dashboard ([b5b5604](https://github.com/juancavallotti/octo/commit/b5b5604d22dbd4c8b4b322032c16e1ce9e0610e0))


### Bug Fixes

* **auth:** key web sign-in on the real OIDC subject ([0efdaec](https://github.com/juancavallotti/octo/commit/0efdaecd2ef5b6b57bd62acd19c7e1c66b1fb51f))
* **auth:** key web sign-in on the real OIDC subject ([66b6a0e](https://github.com/juancavallotti/octo/commit/66b6a0ebebad69b77adabded05a230280074ac6a))
* **mcp:** report a stable Octo server identity ([47e537d](https://github.com/juancavallotti/octo/commit/47e537d5e7fcebd088dccc62ae7dd27fef72bb3f))
* **mcp:** report a stable Octo server identity ([a9cf25f](https://github.com/juancavallotti/octo/commit/a9cf25ff344d78264b266378170bdfe4daac2440))

## [0.3.2](https://github.com/juancavallotti/octo/compare/v0.3.1...v0.3.2) (2026-07-05)


### Features

* **deploy:** let rollout edit env and gate required vars ([eb8138e](https://github.com/juancavallotti/octo/commit/eb8138ebbbd2557ccb97a5faec17672e3f14582c))
* **deploy:** rollout & editor deploy — tag-on-rollout, env editing, deployment selection ([2dcc76c](https://github.com/juancavallotti/octo/commit/2dcc76cf150b0b79574e80a67e57a2ce8368f433))
* **editor:** tag+env deploy dialog with deployment selection ([099ed63](https://github.com/juancavallotti/octo/commit/099ed63cf2332f5cefc2d368abc732dd06de5cb1))
* **integrations:** rollout dialog with tag-on-rollout and env editing ([7fcc7af](https://github.com/juancavallotti/octo/commit/7fcc7affa216a59246fcdc53a11fa10e7c0e0eab))


### Bug Fixes

* **deploy:** ignore empty env bindings so they don't clobber .env files ([bfcfea3](https://github.com/juancavallotti/octo/commit/bfcfea375bbdc08e03428f075e6ea7c70815639b))

## [0.3.1](https://github.com/juancavallotti/octo/compare/v0.3.0...v0.3.1) (2026-07-05)


### Features

* **integrations:** 2-column detail grid + compact deployments ([9ba1984](https://github.com/juancavallotti/octo/commit/9ba1984631357284523a2b12b2b384ba7826614a))
* **integrations:** active-version selector scopes resources to a tag ([410da92](https://github.com/juancavallotti/octo/commit/410da92398e6be483497e268324df723083e3ff2))
* **integrations:** attribute integration creator and last editor ([728a3cb](https://github.com/juancavallotti/octo/commit/728a3cb3f88f7b818284e37a8c3e0e2bcb428d10))
* **integrations:** enforce unique integration names ([c4f2a7b](https://github.com/juancavallotti/octo/commit/c4f2a7b9198ca1ce89a87c6f55c3a29aacd37cbe))
* **integrations:** keep rename editor open on duplicate-name conflict ([3d9f58f](https://github.com/juancavallotti/octo/commit/3d9f58fec97c702b4b5f5e71ddec2c2f54de7f52))
* **integrations:** per-pod dockable log panel ([#66](https://github.com/juancavallotti/octo/issues/66)) ([dca6ffe](https://github.com/juancavallotti/octo/commit/dca6ffe49db825265435b2eca7bd9030e052917e))
* **integrations:** source-type icon per integration in the list ([0a33d84](https://github.com/juancavallotti/octo/commit/0a33d847f4870676bd37019fa2871b0b78e2ed54))
* **integrations:** surface required env at deploy time ([#105](https://github.com/juancavallotti/octo/issues/105)) ([7ea85d4](https://github.com/juancavallotti/octo/commit/7ea85d4f02aeb24bb48fc9ff36c743f51c6ac66b))
* **integrations:** version-driven deploy UX + env-file aware deploys ([c19c36c](https://github.com/juancavallotti/octo/commit/c19c36c8028334311d3c5bbdc55f61507775c3a6))


### Bug Fixes

* **deploy:** keep OIDC auth alive across Cloud Build deploys ([07824d1](https://github.com/juancavallotti/octo/commit/07824d1b054fa8928a79cf019769bf3ca89c87af))
* **deploy:** keep OIDC auth alive across Cloud Build deploys ([386578b](https://github.com/juancavallotti/octo/commit/386578b117aff6706e964be210a179fa01a285c7))
* **rbac:** grant orchestrator pods/log and secrets access ([70e5bf8](https://github.com/juancavallotti/octo/commit/70e5bf890aa3d96a0866e0af218a72d11f7d8c01))

## [0.3.0](https://github.com/juancavallotti/octo/compare/v0.2.3...v0.3.0) (2026-07-04)


### ⚠ BREAKING CHANGES

* **types:** Message is no longer JSON-only by contract. Body may now hold a raw-content payload ({contentType, rawData}) when RawContent is true; consumers that assumed Body is always decoded JSON must account for the raw-content mode.

### Features

* **ai-agent:** bind resources as loadable skills ([c1c2afc](https://github.com/juancavallotti/octo/commit/c1c2afcc12d044dca6279227a2297a13acbe4c38))
* **cli:** add eval command to evaluate CEL expressions ([cda20a2](https://github.com/juancavallotti/octo/commit/cda20a280e3db22dd7f75f331aab25ca1267b49b))
* **editor:** add markdown support to resources ([ca4a1f2](https://github.com/juancavallotti/octo/commit/ca4a1f2e74612c907081239930c83ef98422945c))
* **editor:** add read-only Resources tab with scope reconciliation ([7946506](https://github.com/juancavallotti/octo/commit/7946506d5213b0623657f19b50f4f084f08012bf))
* **editor:** add ResourceStore capability for the Resources tab ([167556b](https://github.com/juancavallotti/octo/commit/167556bbea2ce7c6a6cc3e974177f7019a0f6bda))
* **editor:** add skills field to the ai-agent block ([8ebc3af](https://github.com/juancavallotti/octo/commit/8ebc3af593e251eba6a6f359fd141a2819946910))
* **editor:** add the mcp-router block with the MCP logo ([f82e269](https://github.com/juancavallotti/octo/commit/f82e269662767980374cd54e23fecbbf60cf9d55))
* **editor:** auto-select Logs tab when a run starts ([9f146b8](https://github.com/juancavallotti/octo/commit/9f146b83e725a37281c1661a80cd3f4fa06e194a))
* **editor:** back the Dev .env panel with the resource store ([4eec407](https://github.com/juancavallotti/octo/commit/4eec407fe97e1402f0ae2999b81a87dcd4dc1712))
* **editor:** edit resource content with syntax highlighting + autosave ([df705f0](https://github.com/juancavallotti/octo/commit/df705f0659598d1e11276fa726f5acc1cef51846))
* **editor:** expose rawBody/contentType in capabilities schema ([f1daf6f](https://github.com/juancavallotti/octo/commit/f1daf6f117ac8c8add700ea526d554023b07ba23))
* **editor:** highlight {{ }} expressions and use a monospace editor ([321038a](https://github.com/juancavallotti/octo/commit/321038a4b3455c7efbfcf1a48fbef7f939b1b9b9))
* **editor:** let flows grow beyond the canvas width instead of wrapping ([0bc94aa](https://github.com/juancavallotti/octo/commit/0bc94aa54a7b4f109ae377285c3768d793c50109))
* **editor:** manage resources from the tab — create, delete, scope ([6318743](https://github.com/juancavallotti/octo/commit/63187431e3ee5045546aba24ef6b00ef93d0a8b7))
* **editor:** move resources by drag via a provider move op ([f905f04](https://github.com/juancavallotti/octo/commit/f905f0402f4ebac3d28124c918738456d03df522))
* **editor:** persist console panel height to localStorage ([54e05bc](https://github.com/juancavallotti/octo/commit/54e05bc44c78216fce461e732f2f5020d2626e55))
* **editor:** Resources tab — file manager + syntax-highlighted editor ([be2f779](https://github.com/juancavallotti/octo/commit/be2f77960ba3a74a89ade85de32ad164e2acd32d))
* **editor:** show all .env.dev keys in Dev env panel with declare shortcut ([987d524](https://github.com/juancavallotti/octo/commit/987d524f5b315f976da8b8cc2984967a77960936))
* **editor:** surface template resources in the editor ([74cdabb](https://github.com/juancavallotti/octo/commit/74cdabb788e43713a433007dfac29f624cdba4cf))
* **editor:** thread the integration id through the run transport ([9e32886](https://github.com/juancavallotti/octo/commit/9e3288671cb0f1376f90347430aff0c9fd93f41f))
* **engine:** add rawBody option to set-payload and template-resource ([fbf23ff](https://github.com/juancavallotti/octo/commit/fbf23fffb2856b92658caba83b23b1e1b74727d9))
* evaluate CEL expressions via the runtime CLI and MCP ([6eca919](https://github.com/juancavallotti/octo/commit/6eca9197a9784f7086f8ab4875ac1e017c6bc87d))
* **expr:** add toFormData/fromFormData CEL functions ([760497f](https://github.com/juancavallotti/octo/commit/760497fd02356b3d7eb487fb3a8046c4c12a1164))
* **expr:** add toJson/fromJson CEL functions ([81bfd19](https://github.com/juancavallotti/octo/commit/81bfd198f9c7fe3d657763c41edd8f4b0efe9c83))
* **httpclient:** capture non-JSON rest responses as raw content ([8ad25da](https://github.com/juancavallotti/octo/commit/8ad25da78f78c43af05b0a136c1b037040680dea))
* **http:** serve and source raw-content bodies ([64ef480](https://github.com/juancavallotti/octo/commit/64ef4801b22d2b345a9b6d6f5e17740e450986dd))
* **mcp-router:** expose a flow as a stateless MCP server ([adfb5ef](https://github.com/juancavallotti/octo/commit/adfb5ef2b6242d402f562ca7114e4fef6d9568cb))
* **mcp:** add evaluate_cel tool to test CEL expressions ([47da071](https://github.com/juancavallotti/octo/commit/47da071ccd38d5296c0601ef9873e6ae7a0962b6))
* **mcp:** add raw-content example ([d3af832](https://github.com/juancavallotti/octo/commit/d3af832624c3eea80e3fc3fc2236b79711cd8adb))
* **mcp:** add resource-management port, tools, and env-var awareness ([47eaea4](https://github.com/juancavallotti/octo/commit/47eaea43cd79e82920a0197336552128bbe338ef))
* **mcp:** resource management + env-var awareness ([3df7f9f](https://github.com/juancavallotti/octo/commit/3df7f9f1f37304627ee8152826d965046243caf7))
* **mcp:** supply integration resources to run and invoke tools ([891af8f](https://github.com/juancavallotti/octo/commit/891af8f808d0a19f9a85a494036f0f39ee2b6682))
* **orchestrator:** add integration resource CRUD API ([8097629](https://github.com/juancavallotti/octo/commit/80976293bed833fd3afa0594ff712e2130b1f6b9))
* **orchestrator:** freeze resources on tag and serve them by snapshot ([4b8d47e](https://github.com/juancavallotti/octo/commit/4b8d47ecca264bd9256ad0a6730cc5603a0fce83))
* **orchestrator:** inject OCTO_SNAPSHOT_ID into deployed pods ([7f2add5](https://github.com/juancavallotti/octo/commit/7f2add578901bd6ccc6e5b6893ae038725f32690))
* **platform:** add a resources panel to the integration manager ([706e60b](https://github.com/juancavallotti/octo/commit/706e60bcf7c92c879a8b16cf219ac587c390ac1b))
* **platform:** add resource update/upsert to the orchestrator client ([063971a](https://github.com/juancavallotti/octo/commit/063971afd00c397840764283a5e78215557866aa))
* **platform:** back MCP resource tools with the orchestrator ([26cb313](https://github.com/juancavallotti/octo/commit/26cb31310bbf240de15e42d86bc6e179c0c0cab8))
* **platform:** back the editor Resources tab with the orchestrator ([6d066aa](https://github.com/juancavallotti/octo/commit/6d066aab6299ac8dd59459ffd14156ec9490da91))
* **platform:** propagate RawContent over NATS ([e3142b4](https://github.com/juancavallotti/octo/commit/e3142b4950501e536730b29ececd6c8acb4cba35))
* **platform:** resolve run resources from the orchestrator ([a820080](https://github.com/juancavallotti/octo/commit/a8200806eeb313b1751be9c4fd7e4ff7a029e5fb))
* **platform:** upload resource files instead of inline content ([aae4ddb](https://github.com/juancavallotti/octo/commit/aae4ddba171f974239e20726de192d5324973705))
* ResourceLoader — env resources & template resources ([4571cf7](https://github.com/juancavallotti/octo/commit/4571cf756f4b8e5147d7ad8f86016b088e55e67c))
* **run-host:** add evalCel to shell out to `octo eval` ([1a35425](https://github.com/juancavallotti/octo/commit/1a35425a92938c0c3b1a49c0e47ab0a32b4b0e8c))
* **run-host:** auto-inject the .env.dev resource into runs ([07c0508](https://github.com/juancavallotti/octo/commit/07c0508e33d14876635b423aced8eec42ec5fa33))
* **run-host:** stage declared resources into the run namespace dir ([de81dd8](https://github.com/juancavallotti/octo/commit/de81dd8e37c7297d93c603470c7e9303a361ba69))
* **runtime:** add ResourceLoader interface, standalone loader, and noop ([e17f45b](https://github.com/juancavallotti/octo/commit/e17f45b55a34a0eb71017deb05c7f403cf4c22c2))
* **runtime:** add resources config section and watch wiring ([f469d80](https://github.com/juancavallotti/octo/commit/f469d809ed129ab4faa635b1e12e8d18dfb8ad77))
* **runtime:** centralize message CEL and add templateResource(id) everywhere ([39d2cc2](https://github.com/juancavallotti/octo/commit/39d2cc21eefeb0c92147db862781d659a6f80558))
* **runtime:** combine env resources and add the template-resource block ([9baeb3a](https://github.com/juancavallotti/octo/commit/9baeb3a57f8fc8be5a19c0836e2cad6d906b81cb))
* **runtime:** declare template resources with optional alias, fail-on-deploy ([bd5f0d3](https://github.com/juancavallotti/octo/commit/bd5f0d3035c9be23d6f8f834b4605bc13e9c76e7))
* **runtime:** load k8s resources from the orchestrator by snapshot ([bcac578](https://github.com/juancavallotti/octo/commit/bcac57865e3c96ad9720bd1689725d2c2e7f7057))
* **sql:** add integration resource tables ([c5e3562](https://github.com/juancavallotti/octo/commit/c5e3562e5e00ac3b66c3261aeb80cc055b28a902))
* **standalone:** add a filesystem resource write path ([e1833a6](https://github.com/juancavallotti/octo/commit/e1833a622ad27af0c3e7b61758e419d23fadd398))
* **standalone:** back MCP resource tools with local disk ([fb093e4](https://github.com/juancavallotti/octo/commit/fb093e473ad86133fd3f39e838be06cb3360afac))
* **standalone:** back the Resources tab with local-disk files ([0083338](https://github.com/juancavallotti/octo/commit/0083338af1933571836bb47c572446c376289867))
* **standalone:** resolve run resources from the flows dir ([18772bc](https://github.com/juancavallotti/octo/commit/18772bca91d051eba53649e7f008ae41cf0f882b))
* supply integration resources to editor and MCP runs ([010d982](https://github.com/juancavallotti/octo/commit/010d982c8bfb66a4cc0dce1020d2f06558cb8846))
* **types:** add RawContent mode to Message ([3698b36](https://github.com/juancavallotti/octo/commit/3698b36b435eab4393d8d15a7a8170bfde2ffc79))


### Bug Fixes

* **cli:** wrap json.Marshal error in eval command ([cfc071a](https://github.com/juancavallotti/octo/commit/cfc071a95cff0723e85bf9ad70e008fdfa5bfe88))
* **editor:** add top padding to flow board so flows clear launcher chips ([97b2400](https://github.com/juancavallotti/octo/commit/97b240087bd41729c59c4dba138e24daa9fe7f7f))
* **editor:** show a placeholder for an unset required reference ([f240568](https://github.com/juancavallotti/octo/commit/f240568276b457376cb377d1afe5c4a565ebb4b9))
* **editor:** stop stripping the trailing slash off run-proxy URLs ([8004a23](https://github.com/juancavallotti/octo/commit/8004a23d4ea6ecf82277d372dcb5ca70cc1b1c1a))
* **expr:** silence ireturn on CEL binding functions ([25fa7e5](https://github.com/juancavallotti/octo/commit/25fa7e505280f10f11738dea47090d44606ae0f4))
* **mcp-router:** satisfy linters in mcp.go ([e6975b3](https://github.com/juancavallotti/octo/commit/e6975b30d4aa3a3396ec2c8591c6f27e21268655))
* **platform:** don't pull run-host into the client bundle ([56ea6f0](https://github.com/juancavallotti/octo/commit/56ea6f06275657e5a9be0cfacf3664cfac3c7b5b))
* **platform:** let run-proxy URLs bypass the OIDC session gate ([61808f6](https://github.com/juancavallotti/octo/commit/61808f63ec296687290d1c484cf63d7665336a72))
* **platform:** make resource store React Compiler-safe ([6a6b28e](https://github.com/juancavallotti/octo/commit/6a6b28ec2b74a1b07d3d5db84b699ded0931cb0f))
* **runtime:** satisfy golangci-lint ([378c100](https://github.com/juancavallotti/octo/commit/378c100498ae083d91837e42181bde4025c61c6a))


### Refactoring

* **runtime:** centralize CEL activation and source-payload compilation ([3cc621c](https://github.com/juancavallotti/octo/commit/3cc621cfd3cdcb265ad7ab0827df5ae1a9cfbe07))


### Documentation

* **ai-agent:** document skills with a sample and MCP example ([dac8dca](https://github.com/juancavallotti/octo/commit/dac8dca42127c0e425adbf059e83f230eccca41a))
* document raw-content mode and JSON/form CEL functions ([3e4901b](https://github.com/juancavallotti/octo/commit/3e4901ba7447dade856c0bc1a26386a01277a0ac))
* document resource staging and .env.dev for editor and MCP runs ([af48b39](https://github.com/juancavallotti/octo/commit/af48b39156ff62f34a1d7c661faf4754451cc9fe))
* document resources in the cloud ([08d02b3](https://github.com/juancavallotti/octo/commit/08d02b36f009e7b46b06588f119b5233d53ebfbe))
* document resources, the template-resource block, and templateResource() ([459fda9](https://github.com/juancavallotti/octo/commit/459fda90c8467b4c307d6d69d42d04b91158098c))
* **mcp-router:** document the block with a sample and MCP example ([bb17013](https://github.com/juancavallotti/octo/commit/bb170135e2084af7d39eea087014af39f7182b95))
* **samples:** add ai-quote-cache showing LLM + cache + transform over HTTP ([014ae41](https://github.com/juancavallotti/octo/commit/014ae41f9069b94ce3daf3f1320c28bc108096b6))
* **samples:** add raw-content example flow ([b744d80](https://github.com/juancavallotti/octo/commit/b744d80e91d01110cb491eeb173360f9bb6ed0a1))
* **samples:** add resources-demo showing env resources and templates ([b9feef0](https://github.com/juancavallotti/octo/commit/b9feef05aa84fc2ebeae72bd415cba00135a23b2))

## [0.2.3](https://github.com/juancavallotti/octo/compare/v0.2.2...v0.2.3) (2026-07-02)


### Features

* **events:** add events connector for broadcast pub/sub ([a364ea3](https://github.com/juancavallotti/octo/commit/a364ea371d211e2484d67df7b2ceb080380cc4b0))
* **mcp:** add invoke_flow and list_flows tools ([dfaac24](https://github.com/juancavallotti/octo/commit/dfaac24c8fa1ca5d011c86904922380fb76bb75d))
* **mcp:** add write-effective-integrations design prompt ([4c20362](https://github.com/juancavallotti/octo/commit/4c20362e938ef0dcc9e268fb49e11e148abcbbf9))
* **mcp:** run a single flow (output + logs) and add design-best-practices prompt ([90546dd](https://github.com/juancavallotti/octo/commit/90546dde78415df3af967f3afa662a120e2ea794))
* **platform:** add one-click Deploy button to the editor ([5f1a74d](https://github.com/juancavallotti/octo/commit/5f1a74d8fda815451ca6664728ce46753c655bf1))
* **platform:** download and upload integration YAMLs ([#61](https://github.com/juancavallotti/octo/issues/61)) ([3148a5d](https://github.com/juancavallotti/octo/commit/3148a5d156e10b9ee53cce6e3ec4ed4bbc9e9823))
* **platform:** duplicate an integration from the manager and editor ([81acc97](https://github.com/juancavallotti/octo/commit/81acc97be0d2294ad32b67689275facf5be0a9a5))
* **platform:** rename an integration from the file manager ([a533b34](https://github.com/juancavallotti/octo/commit/a533b3430f2818b80e69b44399764101ef855876))
* **platform:** rename file-manager "Open" button to "Edit" ([c42a71b](https://github.com/juancavallotti/octo/commit/c42a71bc9f0c58787b6eaac20407b5d550718e8a))
* **platform:** suggest next semver version tag in editor ([4970e09](https://github.com/juancavallotti/octo/commit/4970e0970649834acda3c62d2db53a7f046d573e))
* **platform:** suggest the next version tag in the file manager ([d0e849c](https://github.com/juancavallotti/octo/commit/d0e849c1d66aa21d8a27ff06c545c52fd634095f))
* **run-host:** add one-shot invoke() to run a single flow ([b74cbd7](https://github.com/juancavallotti/octo/commit/b74cbd7e9414564e4c5771c07903df285f4c5a6e))
* **runtime:** add multi-transform block ([a9061fe](https://github.com/juancavallotti/octo/commit/a9061fe20e9a9a9bcbb23ea84567099e62539d16))
* **runtime:** add object-read default and existsVar ([40d96dc](https://github.com/juancavallotti/octo/commit/40d96dc0f6f0e12a1b72efa6d5886c39b2195cea))
* **services:** add Topics broadcast pub/sub ([a4bc435](https://github.com/juancavallotti/octo/commit/a4bc435bd48d9c2c9b1ca0cb78663780d243881a))
* **slack:** look up users by id, not just email ([af6a67d](https://github.com/juancavallotti/octo/commit/af6a67d574b6c2dfa560cc3ef0604a2a7a6b81ca))


### Bug Fixes

* **deploy:** tolerate a missing release/oidc.json ([0d7144c](https://github.com/juancavallotti/octo/commit/0d7144cac2d0e3a5416bb944578b88ef90b58a9c))
* **deploy:** tolerate a missing release/oidc.json in Cloud Build ([5cb010f](https://github.com/juancavallotti/octo/commit/5cb010fc1467c825f3216d83107777e6efcb1e15))

## [0.2.2](https://github.com/juancavallotti/octo/compare/v0.2.1...v0.2.2) (2026-07-01)


### Features

* **editor:** add a read-only YAML preview toggle (closes [#60](https://github.com/juancavallotti/octo/issues/60)) ([2ce0758](https://github.com/juancavallotti/octo/commit/2ce07584b771f0874292d6411ee9ab4708ac735f))
* **editor:** add enrich, agent memory, and clear-agent-memory to schema ([40bd621](https://github.com/juancavallotti/octo/commit/40bd62170a5c30fdc07b2420ec3aabe2dc861752))
* **editor:** add the slack connector and blocks to the schema ([62a3d28](https://github.com/juancavallotti/octo/commit/62a3d2808a63fc80ee7c505e037d049dc00f16e0))
* **editor:** expose flow concurrency fields (workers/buffer/pool) ([864549b](https://github.com/juancavallotti/octo/commit/864549b79dea2612fd902b8ceb22ad4a27fa0efe))
* **editor:** group the component palette into collapsible sections ([c303942](https://github.com/juancavallotti/octo/commit/c303942436ffb88e3c178a0af3732bae5b15314c))
* **editor:** YAML preview, grouped palette, and flow concurrency fields ([d52b1c7](https://github.com/juancavallotti/octo/commit/d52b1c7f31df5247cf05d19c01b95f5fb2da16bf))
* **http:** capture raw request body into an opt-in variable ([7c9f280](https://github.com/juancavallotti/octo/commit/7c9f280133b4ace1dba519ed5ece5abca680b6f5))
* **runtime:** add enrich scope composite block ([01a7e7a](https://github.com/juancavallotti/octo/commit/01a7e7ae384f246162f12feab622c3242efc34b3))
* **runtime:** add per-thread memory to ai-agent ([29d46d4](https://github.com/juancavallotti/octo/commit/29d46d4c5798c7ba8d041d6c30fde27e37d554a0))
* **runtime:** default flow workers to 8 ([be7cc44](https://github.com/juancavallotti/octo/commit/be7cc445786980eb5c7dfabd9d0a83c4568681c3))
* **slack:** add a Slack connector to the runtime ([cdae976](https://github.com/juancavallotti/octo/commit/cdae97698f7a26c81969861ba89829fa18ef9c68))
* **slack:** add the receive path (verify-request and event blocks) ([fc0b505](https://github.com/juancavallotti/octo/commit/fc0b5056cce31e71b9d18c143409d83bb215298d))
* **slack:** add the slack connector core ([e155e60](https://github.com/juancavallotti/octo/commit/e155e600506efd5a23003f71f9eb88744bda07b9))
* **slack:** add the slack-send-message block ([607e09b](https://github.com/juancavallotti/octo/commit/607e09bc926da3389c0be4b56174c6d08329f763))
* **slack:** add user lookup, reaction, and message-update blocks ([0fb1e77](https://github.com/juancavallotti/octo/commit/0fb1e7798877c6243699ec69143124f394b14b60))


### Bug Fixes

* **editor:** render the http source rawBodyVar field ([a2da0ce](https://github.com/juancavallotti/octo/commit/a2da0cebd102021ac0a2f7820e5573d8137efbe2))


### Refactoring

* **runtime:** enrich propagates via CEL expressions ([93dcddb](https://github.com/juancavallotti/octo/commit/93dcddbdbb4e802c7c6f5f13294feb7272ebdba0))
* **slack:** leave the body intact in slack-verify-request ([d39438d](https://github.com/juancavallotti/octo/commit/d39438d74078a09d732f93b6977122d9f32fd836))


### Documentation

* cover ai-agent memory in connectors reference and homepage samples ([c026935](https://github.com/juancavallotti/octo/commit/c026935a93322d0ab834b9cae150e3243ba00e68))
* **runtime:** add enrich and agent-memory samples, docs, and MCP examples ([a088424](https://github.com/juancavallotti/octo/commit/a088424434b671de337d147162fcd707b8021cdd))
* **slack:** add the slack sample, MCP example, and connector reference ([5d27a94](https://github.com/juancavallotti/octo/commit/5d27a94eca15b925bc5d485708582c642f51b3fd))

## [0.2.1](https://github.com/juancavallotti/octo/compare/v0.2.0...v0.2.1) (2026-06-29)


### Bug Fixes

* **deploy:** track helm chart version via release-please ([5a5d142](https://github.com/juancavallotti/octo/commit/5a5d142d5d98ce848ee09796ff7f29fb3935ddec))
* **deploy:** track helm chart version via release-please ([05a9b62](https://github.com/juancavallotti/octo/commit/05a9b62dc081522a30d9c72c328d4ae55b8c7779))


### Documentation

* expand platform docs — clustering, monitoring, queues, blocks ([5088d85](https://github.com/juancavallotti/octo/commit/5088d85091c4bcbc7b96798c13f0f9e086386af5))
* restructure site + rewrite/expand platform docs ([ccd2000](https://github.com/juancavallotti/octo/commit/ccd2000e54d0422ef6e660c894015789144893c0))
* restructure site into a landing page + unified docs section ([c103cd8](https://github.com/juancavallotti/octo/commit/c103cd811dbb7f879287feaa99222af4666d5c4d))

## [0.2.0](https://github.com/juancavallotti/octo/compare/v0.1.8...v0.2.0) (2026-06-29)


### ⚠ BREAKING CHANGES

* RuntimeServices gained a Queues() method; every implementer must provide it.

### Features

* **connectors:** add platform queue source and queue-dispatch block ([6e38534](https://github.com/juancavallotti/octo/commit/6e385340a173a994e8d4929fc2158cb93d06dfbb))
* **core:** add queue runtime-service interfaces + standalone implementation ([7f202c2](https://github.com/juancavallotti/octo/commit/7f202c2568c0a47068287b0f06af21626cd45978))
* **core:** add TeeHandler and LogShipper for log fan-out ([a2469ee](https://github.com/juancavallotti/octo/commit/a2469ee859bf1be9b39a1d9f39214be51ad5acc3))
* **devspace:** run NATS in the local dev cluster ([9f61c5a](https://github.com/juancavallotti/octo/commit/9f61c5afff5d4b056271730c84f4a532d10e9ba8))
* **editor:** add Platform Queue source and queue-dispatch block to schema ([54706d9](https://github.com/juancavallotti/octo/commit/54706d9e30aaae4c681b10d78f3d0d7ed8f966b2))
* expose queues on RuntimeServices and inject NATS_URL into runtime pods ([0982f8f](https://github.com/juancavallotti/octo/commit/0982f8fbc2c7deffd64616d32b5d96529f5b3092))
* **helm:** add NATS broker as a StatefulSet ([3682397](https://github.com/juancavallotti/octo/commit/368239710c0bdc57be1d570c7d1ae58eb7025d0c))
* **logs:** add GET /logs query API with filters and paging ([e9526cf](https://github.com/juancavallotti/octo/commit/e9526cf73d0bd45ff203d6924cde47ff2af04c41))
* **logs:** consume internal.logs into Postgres ([5707557](https://github.com/juancavallotti/octo/commit/57075571277a472e7c6c931e84ea52c0f8c0716e))
* **logs:** filter logs by app name and version ([882d9ad](https://github.com/juancavallotti/octo/commit/882d9ad80bafe6dc37c37987f118587ce5b1257b))
* **logs:** scaffold log-aggregator service ([6bac8e8](https://github.com/juancavallotti/octo/commit/6bac8e81c96099657e802af52aae04823e93c79b))
* **orchestrator:** add user-facing object-store JSON facade with listing ([37fa333](https://github.com/juancavallotti/octo/commit/37fa33326a5745f22ee3cafe3bbbf7625a919ec2))
* **orchestrator:** browse object-store namespaces, clean up secrets ([033fb9b](https://github.com/juancavallotti/octo/commit/033fb9be1275ab1cb37500d70581d491d3453a03))
* **orchestrator:** publish deployment snapshots to NATS, drop in-process hub ([a617317](https://github.com/juancavallotti/octo/commit/a6173173f00ae3ed5c16dac6eb8ceb14b3c78534))
* platform queue blocks (source + queue-dispatch) ([a3372e2](https://github.com/juancavallotti/octo/commit/a3372e2f64537edba9b2c5a5b151af53ae603281))
* **platform:** add /platform/logs view ([0786c18](https://github.com/juancavallotti/octo/commit/0786c18f55bb64668b0ca798b6cf44d2fdea6b89))
* **platform:** add /platform/queues broker monitoring view ([895454e](https://github.com/juancavallotti/octo/commit/895454e71c3e27f5b6168134a573e89c8ab6c8cf))
* **platform:** add a dedicated Deployments page ([6c72444](https://github.com/juancavallotti/octo/commit/6c7244446628a364e2d589bd53b2fbe2571b3e42))
* **platform:** add icons to the management nav tabs ([ac500b0](https://github.com/juancavallotti/octo/commit/ac500b006df575479fa58b9b33afefe565e4bf74))
* **platform:** add logs data layer (client, action, model) ([d311676](https://github.com/juancavallotti/octo/commit/d31167633cf4a1da328f079ace3c2159f2f11b41))
* **platform:** add logs shortcut to the dashboard ([258e742](https://github.com/juancavallotti/octo/commit/258e742ef4082f2bb0ba543d6157f539075026b3))
* **platform:** add object-store BFF and shared listAllDeployments helper ([cfc2e70](https://github.com/juancavallotti/octo/commit/cfc2e70bbe2b8c689e1e3148d2996836a92d2cb6))
* **platform:** add queue-stats data layer over NATS monitoring ([3fb830c](https://github.com/juancavallotti/octo/commit/3fb830cbce7a244f223b35ae0079c39b233f4084))
* **platform:** add the Object Store page (view/edit/create/delete) ([4158cb0](https://github.com/juancavallotti/octo/commit/4158cb0e7f9dcae51e19c895a5b0709249a67fd1))
* **platform:** fan out integration-write events over NATS for editor reload ([750df40](https://github.com/juancavallotti/octo/commit/750df40695248cdbcca13a6a70b6346380da05a7))
* **platform:** filter logs by app name and version with autocomplete ([f08db55](https://github.com/juancavallotti/octo/commit/f08db55667f17fc644483c3e228099c0432e9ae2))
* **platform:** full-width logs view with tailing and URL filters ([6776c10](https://github.com/juancavallotti/octo/commit/6776c10059de8975f689f182d2ed79be90054766))
* **platform:** make the integrations manager bookmarkable ([1b2d09d](https://github.com/juancavallotti/octo/commit/1b2d09dabf2341867376c35ba60ba61e5e46adff))
* **platform:** make the integrations manager bookmarkable via the path ([0f20682](https://github.com/juancavallotti/octo/commit/0f206825b09fa265194667bfed1ba010212404af))
* **platform:** navigation restructure, object store & deployments pages, NATS deployment events ([97ed68c](https://github.com/juancavallotti/octo/commit/97ed68c53549348883ada622ba6c1b46e5c026dd))
* **platform:** pick a namespace in the object store ([3f556b8](https://github.com/juancavallotti/octo/commit/3f556b89f5db782e569812750bc6fdfe6e1b7e60))
* **platform:** return from the editor to the integration in context ([e10e3d4](https://github.com/juancavallotti/octo/commit/e10e3d41bfdf58cf7518a7f7ac746c4975d80ecc))
* **platform:** serve deployment-status SSE from NATS, drop orchestrator proxy ([c118210](https://github.com/juancavallotti/octo/commit/c118210f60ff594105c8fe4e4bc91a6e7424210f))
* **platform:** show app version as a pill in the logs table ([4e6b35e](https://github.com/juancavallotti/octo/commit/4e6b35e28c0dc670c9757eff57ca41375b327dfb))
* **platform:** show pods and scale on the deployments page ([ed0f12b](https://github.com/juancavallotti/octo/commit/ed0f12ba2e3915497fe1fda70fc58bdc3dc76006))
* **platform:** show queue destinations on the queues view ([f62192b](https://github.com/juancavallotti/octo/commit/f62192b68f11d199299d2476d33c9e51dfba7bc6))
* **platform:** show the section nav on every page, including the dashboard ([575b0c1](https://github.com/juancavallotti/octo/commit/575b0c1958f60479b4be93ded764036cebc9b351))
* **platform:** thread namespace through the object-store BFF ([4d29daf](https://github.com/juancavallotti/octo/commit/4d29dafdcf4cd3b651c9ae85e89fde2f4b2e714b))
* queues as a runtime service (request-reply + point-to-point) ([c4fc59b](https://github.com/juancavallotti/octo/commit/c4fc59b98a1918b55618240065487d8e58ca0c95))
* **runtime:** tee process and connector logs to the sink ([081f1ae](https://github.com/juancavallotti/octo/commit/081f1ae446aa4fc555efc2c5a266eebba3a61477))
* **services:** add NATS-backed queues for the k8s module ([13dbdc9](https://github.com/juancavallotti/octo/commit/13dbdc935bd103c6bc561a9c4f137201675955ad))
* **services:** ship runtime logs to internal.logs in k8s ([6bbb604](https://github.com/juancavallotti/octo/commit/6bbb60436b9a52200e56b060a32843873c101328))
* **sql:** add logs table and indexes ([a840b5a](https://github.com/juancavallotti/octo/commit/a840b5a4c8143db2a742e7f0234241cdc3605de5))
* stamp app name/version onto shipped logs ([ec9c976](https://github.com/juancavallotti/octo/commit/ec9c97649a56c691768c9ae663ebde4f5f6b65cb))


### Bug Fixes

* **platform:** render signed-in routes per request so the account tile shows ([5e9f2f3](https://github.com/juancavallotti/octo/commit/5e9f2f3521e4a55a35c5fd64a2cbeb9dde2da79b))
* **terraform:** avoid sensitive for_each in kv encryption block ([9538143](https://github.com/juancavallotti/octo/commit/95381433c540ad3ba7a3d3f4fcaf4bddc7e21bf1))
* **terraform:** avoid sensitive for_each in kv encryption block ([0e9abe4](https://github.com/juancavallotti/octo/commit/0e9abe4cb6c2b517b548bfe1e27ed9e816d2ceac))


### Refactoring

* **helm:** organize templates into per-service folders ([cbcbb44](https://github.com/juancavallotti/octo/commit/cbcbb44735779a24cb99acd806af5cc952c2d545))
* **platform:** split management into per-route header tabs ([d395e52](https://github.com/juancavallotti/octo/commit/d395e522e1b550ed8178b0e0d30a0c3f007a240a))


### Documentation

* document the platform queue source and queue-dispatch block ([7b6fc27](https://github.com/juancavallotti/octo/commit/7b6fc270e5f114b938ba3b389812c88f8d249a1f))
* **samples:** add queue-loadbalance example for the platform queue blocks ([e4d903b](https://github.com/juancavallotti/octo/commit/e4d903b596acbdaf9f558979b6572814946f722a))
* **site:** add State & clustering and MCP authoring guides ([e265e47](https://github.com/juancavallotti/octo/commit/e265e475afcd43093d4269171a03568222eba5d8))
* **site:** document state/cache blocks, OAuth2, version tags & global now ([58b84c4](https://github.com/juancavallotti/octo/commit/58b84c47a62d9472e581119312fcfbd7ea446b6b))
* **site:** document the 0.1.7–0.1.8 features (state, versioning, MCP) ([88a22d9](https://github.com/juancavallotti/octo/commit/88a22d98fe387e48fb49f37650b76fd507c2a0e2))
* **site:** refresh landing page for the 0.1.7–0.1.8 wave ([057ab50](https://github.com/juancavallotti/octo/commit/057ab5045117cae3e9a6ccb8fa8bd97b57e349e4))

## [0.1.8](https://github.com/juancavallotti/octo/compare/v0.1.7...v0.1.8) (2026-06-27)


### Features

* **core:** add an object-delete block ([7bcb535](https://github.com/juancavallotti/octo/commit/7bcb53571d5185115ffdab36418328be45116ae5))
* **editor:** add a copy button for the running test URL ([d9b4d5b](https://github.com/juancavallotti/octo/commit/d9b4d5bda7459625a3377256c88a322c9934b158))
* **editor:** live-reload the open file on an external write ([9d56a9a](https://github.com/juancavallotti/octo/commit/9d56a9a81249e9e5ac37aa96a413935cd7b17a58))
* **editor:** render scopes as a single compact box ([efba420](https://github.com/juancavallotti/octo/commit/efba420d2f81b1831128bf596f51cf5cb23f788c))
* **events:** add @octo/events in-process bus + SSE plumbing ([833c68a](https://github.com/juancavallotti/octo/commit/833c68ac52f6bd3fae70a383708173ee52fac3ec))
* **http:** add @octo/http fetch-to-result abstraction ([617a308](https://github.com/juancavallotti/octo/commit/617a308d0a40c59da812292fcb1e0f5c47779abd))
* **mcp:** add validate_definition tool ([b3990a7](https://github.com/juancavallotti/octo/commit/b3990a7b07ed94222b84262e88ea1d3d91d5b82c))
* **mcp:** handler factory via mcp-handler ([d5cd4b1](https://github.com/juancavallotti/octo/commit/d5cd4b18abf930397a78ebef87420ee473c3168a))
* **mcp:** integration CRUD tools ([453d396](https://github.com/juancavallotti/octo/commit/453d396867a7fc07ec34a4030dfaf92a0be8238d))
* **mcp:** point the authoring prompt at the docs ([81b4c7e](https://github.com/juancavallotti/octo/commit/81b4c7e532d7ca4567a18cf289afa5a4a397d529))
* **mcp:** run-control tools and per-session namespace ([e7d8a05](https://github.com/juancavallotti/octo/commit/e7d8a05ec96cb18219ecf86efce1bef23dda7535))
* **mcp:** runtime-schema resource and authoring prompts ([70677b4](https://github.com/juancavallotti/octo/commit/70677b4c34386478c54e09de3723f848ef4f45e3))
* **mcp:** scaffold @octo/mcp package ([be37192](https://github.com/juancavallotti/octo/commit/be371926230bb25b2cf86729278e6d9aec66840c))
* **mcp:** serve worked examples as resources ([e974123](https://github.com/juancavallotti/octo/commit/e9741236568116d8c1e38756db6a097e1fa203cd))
* **orchestrator:** add users and per-user API keys ([257a9bd](https://github.com/juancavallotti/octo/commit/257a9bd9a245596a0b30e486ff14d8f4eb240491))
* **platform:** add an Account API keys management page ([9e8fdf7](https://github.com/juancavallotti/octo/commit/9e8fdf7d690002571202d2d0ea165cb366753e96))
* **platform:** add API-key server actions and orchestrator client ([30fbee6](https://github.com/juancavallotti/octo/commit/30fbee6ab6c5fde87f890bfc91b86c318287a2d6))
* **platform:** bootstrap a user on sign-in and expose session.user.id ([a333971](https://github.com/juancavallotti/octo/commit/a3339713ec8e19b4115121ccb9c052d88afc414a))
* **platform:** disable delete for deployed version tags ([f1f6b9c](https://github.com/juancavallotti/octo/commit/f1f6b9c8bb0d652e335be795cc0942784e8c09c8))
* **platform:** expose MCP at /mcp behind per-user API keys ([716f85a](https://github.com/juancavallotti/octo/commit/716f85a3eab46be3b4dc4d3273c9221066052e2e))
* **platform:** expose the MCP server at /mcp behind an API key ([37d528b](https://github.com/juancavallotti/octo/commit/37d528bb09b633b4bbf9677c35b85a2483d62b7c))
* **platform:** high-level orchestrator client and auth gates ([2726130](https://github.com/juancavallotti/octo/commit/27261309de65ab7edd2c9c37848b4b8d640bba77))
* **platform:** publish + stream integration writes for live reload ([c25e8b3](https://github.com/juancavallotti/octo/commit/c25e8b3b6559fb0143e8b98ba6333edd059db5b4))
* reusable MCP server for Octo integrations (standalone) ([914945b](https://github.com/juancavallotti/octo/commit/914945b872565dc0d19b1988d15ddf27ebef22d2))
* **standalone:** expose the integration MCP server at /mcp ([520fa4f](https://github.com/juancavallotti/octo/commit/520fa4feaca87e36f0c1034722f78a0145fdf4c6))
* **standalone:** publish + stream integration writes for live reload ([1f373eb](https://github.com/juancavallotti/octo/commit/1f373eb6115992d960a80d7eac1c44bb46371954))


### Bug Fixes

* **deploy:** avoid sensitive values in helm_release for_each ([08d7466](https://github.com/juancavallotti/octo/commit/08d7466e79b38ac70ed6b744353952a6493a688d))
* **deploy:** avoid sensitive values in helm_release for_each ([16c484f](https://github.com/juancavallotti/octo/commit/16c484f45c027de1f98edc092690ea6d49570f94))
* **docker:** link @octo/mcp and @octo/http manifests for the image build ([87a9355](https://github.com/juancavallotti/octo/commit/87a93556820f7f0533d9ad115cda106417cef60c))
* **mcp:** treat validation as advisory, don't gate runs on it ([7719d77](https://github.com/juancavallotti/octo/commit/7719d779a031778f9bfbcf396925ba7117b14124))
* **platform:** orchestrator availability probe on non-JSON /healthz ([6f5010f](https://github.com/juancavallotti/octo/commit/6f5010ffcfbce303ec286aafe42142655dfd5c2f))
* **snapshot:** block deleting a tag that is currently deployed ([5db4e0e](https://github.com/juancavallotti/octo/commit/5db4e0ed68556705c59f82c4aa64616c45b9f0ce))


### Refactoring

* **platform:** availability via action; retire forward()/proxy() ([53b3df2](https://github.com/juancavallotti/octo/commit/53b3df2fc9173c349d88cad8f28dbf0933092cd3))
* **platform:** deployments via server actions ([df4055d](https://github.com/juancavallotti/octo/commit/df4055dea5fca948ca3702c63caebb094e21d022))
* **platform:** folders, integrations, snapshots via server actions ([634cf99](https://github.com/juancavallotti/octo/commit/634cf99a254b2a8dc79572ce30c77a320c203016))
* **platform:** run-control via server actions ([a5dc2cd](https://github.com/juancavallotti/octo/commit/a5dc2cd6ab0aa141e88299f449bf086a003eeecb))
* **platform:** secrets via server actions ([3584420](https://github.com/juancavallotti/octo/commit/3584420085ff49a77767b2dfe8b57ccfdbd48a1a))
* **standalone:** filesystem via server actions ([4befb8e](https://github.com/juancavallotti/octo/commit/4befb8e5ef66935e76d9544e5701d416a714fc62))
* **standalone:** run-control via server actions ([d4cf1bc](https://github.com/juancavallotti/octo/commit/d4cf1bc25fdc280c3b60ddd943b334d845fbc40c))


### Documentation

* prefer server actions over API routes for Next.js apps ([9b805e7](https://github.com/juancavallotti/octo/commit/9b805e761e0097dc0ce6159c0f2a579b72f9472d))

## [0.1.7](https://github.com/juancavallotti/octo/compare/v0.1.6...v0.1.7) (2026-06-26)


### Features

* **blocks:** cache-scope and invalidate-cache ([95df7cd](https://github.com/juancavallotti/octo/commit/95df7cd615852acdd0cde726646ea8a9be8b10c6))
* **blocks:** object-read and object-write blocks ([6ad428d](https://github.com/juancavallotti/octo/commit/6ad428d4b8f82914c6de8e677bd0de4a84fb0db1))
* **cli:** select and wire the runtime services module at startup ([734b52a](https://github.com/juancavallotti/octo/commit/734b52a974d430cca60cbe579dbf2e7f9a8e51e7))
* **core:** add runtime services interfaces (leader election + KV) ([be9e30d](https://github.com/juancavallotti/octo/commit/be9e30dde634c67fb2f7d7aae6b873f37d293058))
* **cron:** fire a schedule once across replicas via leader election ([db837d7](https://github.com/juancavallotti/octo/commit/db837d78469b2ae3e2184cfd67cf757192a2e13d))
* **deploy:** generate and wire the KV encryption key ([b3207b8](https://github.com/juancavallotti/octo/commit/b3207b8e70f8e231d8db279b3a80efea9ea11e5d))
* **deploy:** inject k8s runtime services into deployed pods ([8970f0a](https://github.com/juancavallotti/octo/commit/8970f0ab4ae84137354de70ef0324b1ccf6dea3f))
* **deploy:** require a version tag and deploy its frozen definition ([8f8ca5a](https://github.com/juancavallotti/octo/commit/8f8ca5aea4c131beeb0e7ca8f7c5f2033e81b027))
* **deploy:** roll out a live deployment between version tags ([2c3b061](https://github.com/juancavallotti/octo/commit/2c3b0610eef4cdf0d5d4de967a3814c9fcd1f889))
* **editor:** catalog the cache/object blocks and http-client OAuth2 auth ([1672008](https://github.com/juancavallotti/octo/commit/1672008a247f654308f161b8b4358e373734fc65))
* **expr:** expose now (evaluation time) to block CEL expressions ([b10c7de](https://github.com/juancavallotti/octo/commit/b10c7def1f79e7401e43a07347862f6290db8db5))
* **httpclient:** OAuth 2.0 client-credentials auth ([03f6c33](https://github.com/juancavallotti/octo/commit/03f6c33814f960ad6b65b80b52aa8a63bc5a338e))
* **integrations:** collapsible folder tree ([fe4e94c](https://github.com/juancavallotti/octo/commit/fe4e94cc597886b8906464417e35a044ebbe124e))
* **integrations:** drag integrations into folders & reparent folders ([8cc77ee](https://github.com/juancavallotti/octo/commit/8cc77ee073a5eaf5e7d34990b53c1108b4adfb4e))
* **integrations:** reorder folder siblings ([91fa86a](https://github.com/juancavallotti/octo/commit/91fa86a671a2e07ec0d51f1dcf7c15357d8f4a3e))
* **integrations:** reorder integrations within a folder ([b478651](https://github.com/juancavallotti/octo/commit/b478651e4b691f6723839c61a198d7078be53073))
* **orchestrator:** deployment-scoped KV store with encrypted secret namespaces ([c84262c](https://github.com/juancavallotti/octo/commit/c84262c7c353d7b8b663a17b4baab3e6823e419f))
* **platform:** always show an account indicator in the header ([5952f57](https://github.com/juancavallotti/octo/commit/5952f574102361791f428137d359d17d85a8b271))
* **platform:** rollout control, in-app confirm dialog & integrations UX polish ([19c2bf5](https://github.com/juancavallotti/octo/commit/19c2bf5f190353b3d5678f9240bcb825070ae461))
* runtime services — keyed leader election + KV store ([5125144](https://github.com/juancavallotti/octo/commit/51251440100457675988832960b8679ec07186f9))
* **runtime:** inject runtime services into the execution context ([505e09e](https://github.com/juancavallotti/octo/commit/505e09e1f10d9edb96f8164547c560e5366965e3))
* **services:** add a secret store over the KV store via secret namespaces ([8b549a4](https://github.com/juancavallotti/octo/commit/8b549a4b758ba49a0810a8d3ad1f00fac78332ba))
* **services:** add k8s runtime services provider ([04f8c08](https://github.com/juancavallotti/octo/commit/04f8c08a139238cdc2ff1d21e99257705753e243))
* **services:** standalone runtime services provider + selection registry ([e155aca](https://github.com/juancavallotti/octo/commit/e155aca1b7eaa3d0a502e35ca4ff2b01ca26d033))
* **snapshots:** create/list/delete version tags from the page & editor ([79b66fd](https://github.com/juancavallotti/octo/commit/79b66fd12e53177a4f23c2473248909fb03bf871))
* **snapshots:** integration snapshot table & orchestrator module ([90becaf](https://github.com/juancavallotti/octo/commit/90becaf48758909dd8b07e18c1e9cebcaebc6632))


### Bug Fixes

* **blocks:** read cache-scope key/ttl as block fields, not settings ([1e808a1](https://github.com/juancavallotti/octo/commit/1e808a122e98516fc53b9d3fe53524d1fa0a0635))
* **deploy:** refresh octo-pull from metadata on every boot ([fa0a873](https://github.com/juancavallotti/octo/commit/fa0a873baf60b480a427916f4061b60f4aa31ad3))
* **deploy:** strip gcloud chatter from the fetched kubeconfig ([ffa1ea3](https://github.com/juancavallotti/octo/commit/ffa1ea309624c212b17843ad874d95e9468cf456))


### Refactoring

* **core:** export NoopLeaderElection and reuse it in standalone ([cdf444f](https://github.com/juancavallotti/octo/commit/cdf444fbee16b30d1f320da94f66923b70568a24))
* **core:** namespace KV keys and add preset system/user namespaces ([aa48a43](https://github.com/juancavallotti/octo/commit/aa48a43ae6f3f2eec034e31af3c755c4b6a0b6cd))


### Documentation

* **samples:** runtime-services demo flow ([6651e4d](https://github.com/juancavallotti/octo/commit/6651e4dcd0fab68dd9293fb5bfb0a8188741f356))

## [0.1.6](https://github.com/juancavallotti/octo/compare/v0.1.5...v0.1.6) (2026-06-22)


### Bug Fixes

* **ci:** trigger release build from release-please + add pnpm to release job ([7ce2010](https://github.com/juancavallotti/octo/commit/7ce2010d79b152820074dac84d4de73669b81251))
* **deploy:** SSH to the VM as a non-root user from Cloud Build ([7f73255](https://github.com/juancavallotti/octo/commit/7f732555188ca290f2e37b93df693f35254a273c))


### Refactoring

* **deploy:** rename deployed workload + image editor → platform ([182dee6](https://github.com/juancavallotti/octo/commit/182dee6c06d5267989a93a195e7ea07b0fe184e6))

## [0.1.5](https://github.com/juancavallotti/octo/compare/v0.1.4...v0.1.5) (2026-06-22)


### Features

* **platform:** unified navigation — welcome, dashboard, consistent chrome ([c1e450d](https://github.com/juancavallotti/octo/commit/c1e450d92c0c9b3f698baf25527f829bc22086b7))
* **standalone:** add Octo branding logo and favicon ([56f8772](https://github.com/juancavallotti/octo/commit/56f8772dfd7951eb5008cb3d0d30951db7182f75))
* **standalone:** local-disk filesystem (open/save flows) ([b3e3d4d](https://github.com/juancavallotti/octo/commit/b3e3d4d0bc871e57aac7c8558eaa4c74b0b6c795))
* **standalone:** public Docker image + release publish ([f0b0d1c](https://github.com/juancavallotti/octo/commit/f0b0d1cac7ca5b31d96603fd0fb3efc1b7e68b42))
* **standalone:** real file management — name→filename, rename, new, save-opens ([0522388](https://github.com/juancavallotti/octo/commit/0522388e385bb86d685167388f8cf13ee6c1d12a))
* **standalone:** scaffold local app embedding the editor + run ([1e6fd3f](https://github.com/juancavallotti/octo/commit/1e6fd3f0664faa7ddb50225a546aa4dd24007baa))


### Bug Fixes

* **deploy:** make the Cloud Build deploy step self-sufficient ([2c5a71d](https://github.com/juancavallotti/octo/commit/2c5a71dd2dec0dac3ec704e56448e281b75f0fae))
* **deploy:** make the Cloud Build deploy step self-sufficient ([cd582cb](https://github.com/juancavallotti/octo/commit/cd582cbc9ca057895c34d44b1ce3e640976a07fb))
* **site:** render inline markdown in the changelog feed ([307d7c0](https://github.com/juancavallotti/octo/commit/307d7c0ca26b72f84c0355e4e658c831087f5048))


### Refactoring

* **build:** point Docker/CI/deploy at apps/platform with pnpm ([0f756fd](https://github.com/juancavallotti/octo/commit/0f756fd2aaa4ba9db29929f92d112c7dbdd380a3))
* convert to pnpm workspace and move editor to apps/platform ([4042fd6](https://github.com/juancavallotti/octo/commit/4042fd6af46f0197c2a36ac64dcbb156a91df32c))
* **editor:** carve packages/editor reusable library ([7515bf6](https://github.com/juancavallotti/octo/commit/7515bf667e11b41ccd9a88d4b75dca0957e4277c))
* **editor:** make fs/run capabilities optional via EditorRoot ([f778677](https://github.com/juancavallotti/octo/commit/f778677fab154e0f52d0e802f0c3308db61a9eac))
* **fs:** route load/save through a FileSystemCapability ([4d18210](https://github.com/juancavallotti/octo/commit/4d182104714b224554caf9098301dba4ec4e5b26))
* **run:** extract @octo/run-host shared package ([9122fbd](https://github.com/juancavallotti/octo/commit/9122fbdfd45fbcbb9d36bf0873469109496dbf89))
* **run:** inject a RunTransport into RunProvider ([09f3861](https://github.com/juancavallotti/octo/commit/09f38611b1a5992ccb20fa3c3c860dc14ab3c925))
* **standalone:** move /preview + screenshot e2e; task dev -&gt; standalone ([2ef01b4](https://github.com/juancavallotti/octo/commit/2ef01b4bb6b8586f990526e47fd010522321ed93))


### Documentation

* refresh landing page + add Connectors/CEL/Error-handling/Deployment guides ([0aac8a5](https://github.com/juancavallotti/octo/commit/0aac8a522c1a7f9dc0d62ec4694cb093a9c1875c))
* **site:** add Connectors, CEL, Error handling & Deployment guide pages ([dffb2f2](https://github.com/juancavallotti/octo/commit/dffb2f259feb4c4834c192b9e50067571e38d6d3))
* **site:** add editor flow screenshots to What's New ([939f0db](https://github.com/juancavallotti/octo/commit/939f0dbc5bb9a351d0d4b0905ec25e8122c62fc7))
* **site:** add What's New, CEL cheat sheet, AI/error samples, logo ([628f24f](https://github.com/juancavallotti/octo/commit/628f24f7c2ef7bca63793258f16a08c3701cdd4f))
* **site:** cache-bust app.js so the changelog markdown fix loads ([56fa760](https://github.com/juancavallotti/octo/commit/56fa7600c243dcadb1bf4f55b0a9bb342c9cc7b0))
* **site:** document the deploy workflow, k8s platform, refresh roadmap ([0784468](https://github.com/juancavallotti/octo/commit/0784468895cfa108246761dcd5b37bca2a42cd85))
* **site:** run the built ./bin/octo, not `go run`, in quickstart & samples ([5551f35](https://github.com/juancavallotti/octo/commit/5551f357a8b40747c9681fd44452be02c645098c))
* **site:** show an editor screenshot in every sample + fix layout ([11ded96](https://github.com/juancavallotti/octo/commit/11ded964c37a2332d540f213e3b39b3be328824c))
* **site:** sync stale hero version badge to 0.1.4 ([7bcff4c](https://github.com/juancavallotti/octo/commit/7bcff4c8d73d782d17a22f73b42ca4d0679bf93e))

## [0.1.4](https://github.com/juancavallotti/octo/compare/v0.1.3...v0.1.4) (2026-06-21)


### Features

* **connectors:** add ai-mapping leaf block ([dd9ec5f](https://github.com/juancavallotti/octo/commit/dd9ec5f3bfb29e8bfa29840212cb87ee80088d2e))
* **connectors:** add llm-anthropic connector ([46eb024](https://github.com/juancavallotti/octo/commit/46eb0242180f2cfdaf6b09b017ea07dcf23b596d))
* **connectors:** add llm-gemini connector ([9986b47](https://github.com/juancavallotti/octo/commit/9986b47406fe249040d786e25a5d4cdd723b4f32))
* **connectors:** add llm-openai connector ([31618a9](https://github.com/juancavallotti/octo/commit/31618a94c008a18f964be626e9b7804106140793))
* **connectors:** update default LLM models ([2617cc7](https://github.com/juancavallotti/octo/commit/2617cc7b5da729ed21d8b340e740efd692e2cb2b))
* **core:** add provider-agnostic LLMClient interface + DTOs ([360ef71](https://github.com/juancavallotti/octo/commit/360ef719b7e27c74d50f9495f63122a9a85db8c5))
* **deploy:** wire editor OIDC SSO and drop Secret Manager ([d4c28fd](https://github.com/juancavallotti/octo/commit/d4c28fd30fb2debee0b2f1ff229788716a62e700))
* **editor:** add LLM connectors + ai-mapping/ai-retry to capabilities ([1b7746a](https://github.com/juancavallotti/octo/commit/1b7746a18e91d50a5c2be8f23bae014101c89592))
* **editor:** flow-level error path lane + canvas polish ([74db3e4](https://github.com/juancavallotti/octo/commit/74db3e4f7d6c53c6e84fcf52ebcd0e6f24123e11))
* **editor:** OIDC SSO via Auth.js with role-gated BFF routes ([28d5860](https://github.com/juancavallotti/octo/commit/28d5860047bd3c7629cec4cd62e9a50def23e806))
* **editor:** replace scope block with handle-errors ([b674f16](https://github.com/juancavallotti/octo/commit/b674f164068582e7caa8223172fc0f7daa43a6f3))
* **editor:** route-list/tool-list field types for ai-router & ai-agent ([e15d4ff](https://github.com/juancavallotti/octo/commit/e15d4ffee850b14a19b9afbda618fc6a081ca16c))
* **editor:** seed a starter inputSchema for new ai-agent tools ([393b0da](https://github.com/juancavallotti/octo/commit/393b0daa8220cf91ed80c1a52e14f7ff6939a146))
* **editor:** tabbed console with Dev .env values ([766817c](https://github.com/juancavallotti/octo/commit/766817c9cbd9ca301e463ba305ab68d29047edef))
* **engine:** add ai-agent composite ([a6bcbc9](https://github.com/juancavallotti/octo/commit/a6bcbc93fef0e4253a052777e5e694e1963ea606))
* **engine:** add ai-retry composite ([80c2159](https://github.com/juancavallotti/octo/commit/80c21593c2298ee48cec9184e89d0d81cdd0606a))
* **engine:** add ai-router composite ([cbb4779](https://github.com/juancavallotti/octo/commit/cbb47793b22e1f0c560e704c6a1ee2a46a6bf779))
* **http:** propagate vars.httpStatus as the response status ([b808fa1](https://github.com/juancavallotti/octo/commit/b808fa13f2c85ebc159055c8cbee0a4bfdb42c45))
* **log:** include variables in the default log line ([766036e](https://github.com/juancavallotti/octo/commit/766036e9e7872719cb63c98614f1bf9fb28a529e))
* **runtime:** add flow-level error path with recovery ([578e7ef](https://github.com/juancavallotti/octo/commit/578e7efe26bc259e0aa975176eb1f35c7173530f))
* **runtime:** add handle-errors block with structured vars.error ([cca5660](https://github.com/juancavallotti/octo/commit/cca5660adc02269b74fa7038939e55298321a2ea))
* **types,engine:** add BlockConfig AI fields and slot tracking ([f29364b](https://github.com/juancavallotti/octo/commit/f29364b0038abe2db737d60fb4dcd8fce6606b98))


### Bug Fixes

* **ai:** self-healing ai-retry, component LLM logging, route/tool decode ([1003daf](https://github.com/juancavallotti/octo/commit/1003daf7e9f4a809cababd88d53d6b6f287ee7cf))
* **ci:** extract terraform with python3 instead of unzip in deploy step ([3aba0e2](https://github.com/juancavallotti/octo/commit/3aba0e2019b0679709e8a35d34cbfc37dc43c443))
* **ci:** extract terraform with python3 instead of unzip in deploy step ([cad4ab1](https://github.com/juancavallotti/octo/commit/cad4ab1c6196ef8dbe8950f2404add6603757e7e))
* **deploy:** don't rotate adopted Postgres password on import ([3f91f33](https://github.com/juancavallotti/octo/commit/3f91f333ce1de1c9b09bcb435e0c409ace551b71))
* **deploy:** don't rotate adopted Postgres password on import ([6a2f678](https://github.com/juancavallotti/octo/commit/6a2f6786bb82184993262fa68c6e5c6a09192bb6))
* **gemini:** round-trip Gemini 3.x thought signatures in tool loops ([48f38a2](https://github.com/juancavallotti/octo/commit/48f38a2b914b706cefec28c0d06cc7e8371cfeba))


### Documentation

* document error handling + add error-handling sample ([2e8bea9](https://github.com/juancavallotti/octo/commit/2e8bea991f17b55d8bf91f110864c31b0e7a12c9))

## [0.1.3](https://github.com/juancavallotti/octo/compare/v0.1.2...v0.1.3) (2026-06-20)


### Features

* **deploy:** wildcard TLS cert via DNS-01 for integration subdomains ([#37](https://github.com/juancavallotti/octo/issues/37)) ([df99674](https://github.com/juancavallotti/octo/commit/df9967417edbdfedcdfbf4086d433fae6cd9778d))
* **editor:** allocate a port and inject HTTP_PORT for networked runs ([#36](https://github.com/juancavallotti/octo/issues/36) 2/5) ([86627f2](https://github.com/juancavallotti/octo/commit/86627f2ee9fce14dacdeaff4fab11bf7b7c418d1))
* **editor:** namespace editor runs per user ([#36](https://github.com/juancavallotti/octo/issues/36) 1/5) ([443247e](https://github.com/juancavallotti/octo/commit/443247eba505573a011ce7479b09a13712bba209))
* **editor:** reap idle namespaced runs after 1h ([#36](https://github.com/juancavallotti/octo/issues/36) 5/5) ([114c4da](https://github.com/juancavallotti/octo/commit/114c4da282f4043b8f40dff6693179f0e45927ea))
* **editor:** reverse-proxy networked runs at /editor/runs/&lt;ns&gt;/ ([#36](https://github.com/juancavallotti/octo/issues/36) 3/5) ([82e2f16](https://github.com/juancavallotti/octo/commit/82e2f163553ef29ee0053de7f8c076bc0a440b20))
* **editor:** surface the run test URL in the log panel ([#36](https://github.com/juancavallotti/octo/issues/36) 4/5) ([7477b89](https://github.com/juancavallotti/octo/commit/7477b899bdaa9d27d65a05b70209af8bfc7f044d))
* **runtime:** expose declared env vars to CEL as env.NAME ([#34](https://github.com/juancavallotti/octo/issues/34)) ([8e7e48c](https://github.com/juancavallotti/octo/commit/8e7e48cc988e29eebe2b2813116632999701d08b))


### Bug Fixes

* **helm:** grant orchestrator RBAC to manage secrets ([#33](https://github.com/juancavallotti/octo/issues/33)) ([72e60de](https://github.com/juancavallotti/octo/commit/72e60de8ea01a5dd1f86cf52419ebe4c180718aa))
* **http:** release listener on Stop to fix hot-reload port leak ([#22](https://github.com/juancavallotti/octo/issues/22)) ([7c66b56](https://github.com/juancavallotti/octo/commit/7c66b56d93f2f5bf2fb6ae2ff4ac432f8c80d9f4))
* **infra:** order deploy secret IAM grant after the secret exists ([648d3a0](https://github.com/juancavallotti/octo/commit/648d3a0c99a264413e93e4322b3edf59a23db7de))


### Refactoring

* **deploy:** collapse to a single octo.tfvars; drop bootstrap root ([6b3febd](https://github.com/juancavallotti/octo/commit/6b3febd584e50f3596e00986f8a4273946856f02))
* **deploy:** one combined infra root + Cloud Build-driven releases ([d905733](https://github.com/juancavallotti/octo/commit/d9057333845e94bfa036c060fb761bc3802aea00))

## [0.1.2](https://github.com/juancavallotti/octo/compare/v0.1.1...v0.1.2) (2026-06-20)


### Features

* **cluster:** add DevSpace dev mode with hot reload and log tailing ([158dcc5](https://github.com/juancavallotti/octo/commit/158dcc52d44823fb8b340843205629c33accaecb))
* **cluster:** add local k3d dev cluster via DevSpace ([7d65b9f](https://github.com/juancavallotti/octo/commit/7d65b9fced2dad4c9c8bb0c11ba7bd68767eca00))
* **cluster:** local k3d dev cluster via DevSpace (editor+runtime, orchestrator, sql) ([e9cf2a2](https://github.com/juancavallotti/octo/commit/e9cf2a2bf36937e030ab929a9082e60c80618a18))
* deploy integrations as Kubernetes pods ([f1d9f7d](https://github.com/juancavallotti/octo/commit/f1d9f7d1bded654686b7e3e5a6f8d5f1c9ea0cd3))
* **deploy:** Helm chart, Artifact Registry + Cloud Build for GCP ([b81e9aa](https://github.com/juancavallotti/octo/commit/b81e9aa32bd2f3687293271bd0581b45329ac840))
* **deploy:** single-node k3s VM + Terraform-owned Helm release ([bd5f9f0](https://github.com/juancavallotti/octo/commit/bd5f9f0681e96e36f5fc07311288f7067984e268))
* **editor:** bookmarkable /i/[id] route for opening integrations ([5e74c70](https://github.com/juancavallotti/octo/commit/5e74c7087887f3c83f254e75398acd12aabf3918))
* **editor:** deploy and manage integrations from the management UI ([dc0d992](https://github.com/juancavallotti/octo/commit/dc0d992442183f833cbc93a34a6617e67baa5707))
* **editor:** deployment UX — formatting, icons, modal, and scaling ([815700b](https://github.com/juancavallotti/octo/commit/815700bd84eb66e43752916fdde2f8040bbd26cc))
* **editor:** editable title, folder picker and save in title bar ([9705b1b](https://github.com/juancavallotti/octo/commit/9705b1b3ee16b917f17fc0f407484b8d08ed6ecf))
* **editor:** integrate orchestrator integrations & folders ([6dae196](https://github.com/juancavallotti/octo/commit/6dae196c15cc31ccce41c3859eba52495a9682bd))
* **editor:** integrations management route with folder CRUD and detail panel ([a29c13d](https://github.com/juancavallotti/octo/commit/a29c13d7eb1346d3f10dc5c075d7bbb5120c4561))
* **editor:** live deployment status over SSE with a polling fallback ([e3afb57](https://github.com/juancavallotti/octo/commit/e3afb577ed8fd64d535bb9a7849b9702bc18b642))
* **editor:** orchestrator API client and proxy routes ([94e0504](https://github.com/juancavallotti/octo/commit/94e0504f5b102d84f1c32c490b0325548ec8978d))
* **editor:** save the integration with Cmd/Ctrl+S ([4306e07](https://github.com/juancavallotti/octo/commit/4306e079794f96d4da6b870ac0e757db11e91558))
* **editor:** user-chosen deployment slug with live validation ([af17454](https://github.com/juancavallotti/octo/commit/af1745435c5de8018d679be9cce025342f8e3ae7))
* **orchestrator,editor:** external per-integration subdomains ([6dfb6d0](https://github.com/juancavallotti/octo/commit/6dfb6d087cd472675e77918a0c3af199c5b01b73))
* **orchestrator,editor:** richer deployment status ([2451c4f](https://github.com/juancavallotti/octo/commit/2451c4ff4e81ed6e65bc2f25701f4b06a4092657))
* **orchestrator:** add integration repository layer ([7f24c0e](https://github.com/juancavallotti/octo/commit/7f24c0eed16995f129d609f96068622cf7fea4f1))
* **orchestrator:** add integration REST endpoints ([7991942](https://github.com/juancavallotti/octo/commit/7991942c25412bff8d75a550e635aadc2436a21b))
* **orchestrator:** add integration service layer ([8932127](https://github.com/juancavallotti/octo/commit/8932127f7b1f59e051f9c3d7d50757011ba5ac76))
* **orchestrator:** add integrations datamodel to schema ([8712255](https://github.com/juancavallotti/octo/commit/8712255042ec56ec8d60a7d8b0873b0f93d0dd70))
* **orchestrator:** deploy integrations as Kubernetes workloads ([3eae392](https://github.com/juancavallotti/octo/commit/3eae3923dde52d4fb990c89b1521b159936eae18))
* **orchestrator:** folder HTTP API and route wiring ([b5b9544](https://github.com/juancavallotti/octo/commit/b5b9544c284371402db0eb54b24448945ce8d713))
* **orchestrator:** folder repo, types and DB tests ([61f333e](https://github.com/juancavallotti/octo/commit/61f333e1844b423fb4183fb43a3c00b95b016fd0))
* **orchestrator:** folder service with validation and tree assembly ([d6cec19](https://github.com/juancavallotti/octo/commit/d6cec1954970a085521b92c741f8593683a720d9))
* **orchestrator:** HTTP_PORT drives external exposability + port wiring ([0fbb9c2](https://github.com/juancavallotti/octo/commit/0fbb9c222fa61b23203decb01e4cc77ba3f9a077))
* **orchestrator:** integrations + folders datamodel and layered CRUD API ([fd1e864](https://github.com/juancavallotti/octo/commit/fd1e864a1136b725395bfc51a85cdddc23687cd5))
* **orchestrator:** internal endpoints — replicas + stable per-integration Service ([6c10924](https://github.com/juancavallotti/octo/commit/6c10924e5dd16b8748fa85cb85abc6e5afd2c440))
* **orchestrator:** reject duplicate slugs/subdomains across integrations ([f22b7fc](https://github.com/juancavallotti/octo/commit/f22b7fca19bb44960beb3b0800380236c1edaeed))
* **orchestrator:** scale an existing deployment ([e9c0084](https://github.com/juancavallotti/octo/commit/e9c00847937cb8e300dfe840bba1db888864b03e))
* **orchestrator:** single-folder membership schema + db reset task ([c14396b](https://github.com/juancavallotti/octo/commit/c14396bc3315eae2b92a47d41228d8d31b24927a))
* **orchestrator:** unique per-deployment slugs + user-chosen, validated addresses ([986ee8b](https://github.com/juancavallotti/octo/commit/986ee8b5acfac90eb5ac8cfc2857251e14dca438))
* **orchestrator:** watch the cluster via informers and push status over SSE ([02d7ec7](https://github.com/juancavallotti/octo/commit/02d7ec7f39b53fc614da7649aff952bcbe227137))
* **runtime:** standalone octo-runtime image for per-integration pods ([3f23849](https://github.com/juancavallotti/octo/commit/3f23849f41b02c6d23dfab0c43b57c45d84dec8f))


### Bug Fixes

* **deploy:** grant orchestrator patch on deployments so scaling works ([3e78ec6](https://github.com/juancavallotti/octo/commit/3e78ec6f26691e5e18db07f6a159ac06940c485e))
* **editor:** allow saving any state and keep loaded integrations valid ([ff80de6](https://github.com/juancavallotti/octo/commit/ff80de6872c572aba9b98c8313c341b8fd76bcbe))
* **editor:** gate Save on empty/unchanged, not on a missing name ([1065e86](https://github.com/juancavallotti/octo/commit/1065e86f7394678e91157c74c4b3f1d863917bde))
* **editor:** raise folder picker popover above canvas launchers ([57d5425](https://github.com/juancavallotti/octo/commit/57d542554e2c7f9cd25eca57ad2ba19e33d192f4))


### Refactoring

* **orchestrator:** extract pool lifecycle into internal/db ([8189b5f](https://github.com/juancavallotti/octo/commit/8189b5f23e6d25bcd5f2c67dcbe08399955f51cc))


### Documentation

* **deploy:** document the GCP deployment process ([1b62c59](https://github.com/juancavallotti/octo/commit/1b62c594b3f1a81bb327ca8d5652b324f347e9fa))

## [0.1.1](https://github.com/juancavallotti/octo/compare/v0.1.0...v0.1.1) (2026-06-19)


### Features

* **cli:** add --version flag with build date, standardize doc flags ([c2986d9](https://github.com/juancavallotti/octo/commit/c2986d9db3cb40d3558050e3ada8e7155346c6a3))
* **cli:** add a top-level --help page ([8bf2e2a](https://github.com/juancavallotti/octo/commit/8bf2e2a12f7160cc8402b1d73cc9473d817383e6))
* **editor:** add block settings + rename state actions ([23ee8f3](https://github.com/juancavallotti/octo/commit/23ee8f34714ae6e31560cdf839be32161d45bdb9))
* **editor:** add component settings panel ([4f2cb0d](https://github.com/juancavallotti/octo/commit/4f2cb0d29a13bd41f84906c633838a10d1246191))
* **editor:** add connections manager with referential integrity ([c6908c6](https://github.com/juancavallotti/octo/commit/c6908c649769f355576cae1761436416ed665efa))
* **editor:** add in-memory flow document model and reducer ([402b6ff](https://github.com/juancavallotti/octo/commit/402b6ff24fab98917a04c7070205c3b5ce095a66))
* **editor:** add runtime capability schema ([402ac09](https://github.com/juancavallotti/octo/commit/402ac0919edc3ee6c3268988a7474aedd0a8afe3))
* **editor:** add shared drag-and-drop context ([313e5f1](https://github.com/juancavallotti/octo/commit/313e5f1beebd603433d1fb2b902fbd18585e377e))
* **editor:** add source picker dropdown ([f20241c](https://github.com/juancavallotti/octo/commit/f20241c5a9b5f8cad3f3d0dd8f6cb643af6c93f1))
* **editor:** add source schema accessors and icons ([9366fec](https://github.com/juancavallotti/octo/commit/9366feca98686a493bc9ad2d4960fff5eaa4788f))
* **editor:** add source state (configure, select, edit, remove) ([38d17da](https://github.com/juancavallotti/octo/commit/38d17daed38ceb0630646833377113acbc4b4dff))
* **editor:** add string-list and string-map setting editors ([d08b21d](https://github.com/juancavallotti/octo/commit/d08b21d1073722f556f2a5f0195bb831841a7260))
* **editor:** allow deleting flows ([55146de](https://github.com/juancavallotti/octo/commit/55146def083c5e11e0deae1393e235ab78cc7e67))
* **editor:** allow env vars in typed settings via a field toggle ([fd8321e](https://github.com/juancavallotti/octo/commit/fd8321e09d64d5853c7c0b4159cafa8abe0d5afe))
* **editor:** author environment variables ([1d0a7ba](https://github.com/juancavallotti/octo/commit/1d0a7baf3097545152512e285cb97115bc84b9e1))
* **editor:** bootstrap Octo Next.js visual editor module ([101b8fa](https://github.com/juancavallotti/octo/commit/101b8fab0584d47642c22a0696800d01d7891f32))
* **editor:** bootstrap Octo Next.js visual editor module ([33b9b81](https://github.com/juancavallotti/octo/commit/33b9b81f8fd0430f54c480048a82858fdc0d4786))
* **editor:** drag preview overlay ([b5e556e](https://github.com/juancavallotti/octo/commit/b5e556e1c62a68f4f8e2ba14cd5ff7a25305112a))
* **editor:** edit flow name in settings panel ([5c4578a](https://github.com/juancavallotti/octo/commit/5c4578af54773b156a6eae289eeb6c4791fabc86))
* **editor:** edit nested flows in the reducer ([8311445](https://github.com/juancavallotti/octo/commit/8311445abda5b2d6a45918d373f917e288917f7e))
* **editor:** empty start and opt-in source ([d7eb096](https://github.com/juancavallotti/octo/commit/d7eb0969edeef56b276b270e05716a0fe1315e1b))
* **editor:** gate live config sync on validation, lengthen debounce ([a44be19](https://github.com/juancavallotti/octo/commit/a44be19dae5516c225b8e77618c006542cf16bce))
* **editor:** insertion drop targets ([36a7733](https://github.com/juancavallotti/octo/commit/36a7733cf65c6d2d52f5e16b1732fc40c2253ba6))
* **editor:** make switch cases editable from the properties panel ([f6e0899](https://github.com/juancavallotti/octo/commit/f6e08998e214265e57cfe61f80ae9cd602a8f5e7))
* **editor:** multi-flow stacked canvas with schema-driven palette ([0dcfcb1](https://github.com/juancavallotti/octo/commit/0dcfcb1cb6c0b7561955760d8037f98abebf6c4f))
* **editor:** nested composites with drop-in scopes ([02ee38f](https://github.com/juancavallotti/octo/commit/02ee38fed1e418f7d7b8952e38e3d14fb295e679))
* **editor:** recursive composite-slot model ([eb89005](https://github.com/juancavallotti/octo/commit/eb89005839440244200f62f088901828e818af4e))
* **editor:** render connector/flow reference fields as dropdowns ([81618a2](https://github.com/juancavallotti/octo/commit/81618a2296d66b945caf1b487a06bd2588f9210b))
* **editor:** RUN button and bottom log panel ([b1a7ba4](https://github.com/juancavallotti/octo/commit/b1a7ba43fd96aec23ebd56a387733738fc59560a))
* **editor:** run session API with SSE log streaming ([eb5ed51](https://github.com/juancavallotti/octo/commit/eb5ed516e71c7873eafd9a2392fdbacf70ea31d8))
* **editor:** runnable-config rendering and validity gate ([b910411](https://github.com/juancavallotti/octo/commit/b910411fffc9603d71746737c313f4384cf1d7f4))
* **editor:** schema-driven recursive flow canvas ([a5d6b06](https://github.com/juancavallotti/octo/commit/a5d6b060ae221da63c467d538c89c5d0ad5734bb))
* **editor:** schematic node visuals ([ca3326c](https://github.com/juancavallotti/octo/commit/ca3326c122350e1babb393f9741cdd16d15798d6))
* **editor:** show runtime version in the log panel header ([3c96b53](https://github.com/juancavallotti/octo/commit/3c96b53c15f8d0b3b25192237bd5bc220a1c09e1))
* **editor:** source connector binding and slug flow names ([3beab74](https://github.com/juancavallotti/octo/commit/3beab742030107127b695b691b1fdd603e59f56a))
* **editor:** source settings panel and selectable source node ([8706bf3](https://github.com/juancavallotti/octo/commit/8706bf3f759ef2a17124c39f7fddd1cd6d4e831a))
* **runtime:** start a default connector for sources with no explicit binding ([f45f9e3](https://github.com/juancavallotti/octo/commit/f45f9e36161ef4858d62068d576ca85b96778123))


### Bug Fixes

* **cli:** keep watch mode alive when a config fails to build or start ([80d4448](https://github.com/juancavallotti/octo/commit/80d44481a29d5ae751e01c9b040faf24dba3c194))
* **editor:** constrain editor to viewport so canvas scrolls internally ([ab8948a](https://github.com/juancavallotti/octo/commit/ab8948a3d92b83cd9e3ee614b983e813ddaac2b3))
* **editor:** make a source's connector binding optional for 0-1 connectors ([1593cc6](https://github.com/juancavallotti/octo/commit/1593cc6bb3713102397651ebb44f09a1a0890d5c))
* **editor:** make the clear-logs button actually clear while running ([8e27502](https://github.com/juancavallotti/octo/commit/8e27502dec0d9ba746d4747cef1e32c31e395084))
* **editor:** require a configured connector for flow sources ([06a7e9d](https://github.com/juancavallotti/octo/commit/06a7e9ddb0d07227badc76a1d139a7764c9b2fcc))
* **editor:** resolve hydration warning and logo aspect-ratio warning ([1cf65f3](https://github.com/juancavallotti/octo/commit/1cf65f3d23fd0bd5e1d8ed5b95ddb72ead1ad3b5))


### Documentation

* add editor coding standards and register the editor module ([6053981](https://github.com/juancavallotti/octo/commit/6053981cf5099c27d6dea2aa805dab480136fe8a))

## 0.1.0 (2026-06-15)


### Features

* **cli:** add runtime bootstrap command ([5c0a6d7](https://github.com/juancavallotti/octo/commit/5c0a6d73b6d942b0c32bdaac153ebbb72716bff2))
* **cli:** announce a ready banner with the version on boot ([aa42a4a](https://github.com/juancavallotti/octo/commit/aa42a4adaa22cd785b086a4a567dbe702b297e0b))
* **cli:** hot reload, folder configs, direct flow invocation, and flow-ref block ([1fc9e02](https://github.com/juancavallotti/octo/commit/1fc9e026200d436e9b58add687e00f6676f685a5))
* **cli:** hot reload, folder configs, direct flow invocation, and flow-ref block ([877b995](https://github.com/juancavallotti/octo/commit/877b995fac5bbc3ed3e7167ddb5ea7093a5d1056))
* **cli:** standardize runtime logging with slog ([a3fc373](https://github.com/juancavallotti/octo/commit/a3fc373fc8d0bb5e23187b86e7b5186693cfcdf8))
* **cli:** standardize runtime logging with slog ([babf7ca](https://github.com/juancavallotti/octo/commit/babf7ca898c552bdb098746acd81bcd78c08f6f7))
* **config:** environment variable support with declared vars and .env files ([2155c34](https://github.com/juancavallotti/octo/commit/2155c341b8c7b860b9667e2109cc1e9e203fc650))
* **config:** environment variable support with declared vars and .env files ([0b9fc50](https://github.com/juancavallotti/octo/commit/0b9fc50c492c55252f17eaff59c8786f92171fc9))
* **connectors:** add cron source with CEL payload ([99f9370](https://github.com/juancavallotti/octo/commit/99f937043e06a327b714623049e99826e65cddb8))
* **connectors:** add HTTP connector with request/response sources ([cbde39e](https://github.com/juancavallotti/octo/commit/cbde39e92b9fbf1401f0035bea326ef64173bd6b))
* **connectors:** add logger connector ([8b0193f](https://github.com/juancavallotti/octo/commit/8b0193f7f018cdc96fa9dcc0c94c49e03c3e9fc6))
* **connectors:** add noop self-registering connector ([1a344f4](https://github.com/juancavallotti/octo/commit/1a344f4d70712946cb4656f6d0ff91f38707a832))
* **connectors:** database connector (postgres/sqlite) with a sql block ([8767ff3](https://github.com/juancavallotti/octo/commit/8767ff3a194a552af7739cb783522ec06b00a894))
* **connectors:** database connector with postgres/sqlite and a sql block ([bc016a9](https://github.com/juancavallotti/octo/commit/bc016a91d0c8f2f79aaabcfb295fa4cc892e016d))
* **connectors:** http client connector with a rest block, co-locate blocks ([3c658ca](https://github.com/juancavallotti/octo/commit/3c658ca0e6ca0fb03593afb5dc333afdf5813e02))
* **connectors:** HTTP client connector with a rest block, co-locate blocks ([f683177](https://github.com/juancavallotti/octo/commit/f68317786cc5c4c473a08e96cb17d2fd5ada4c7c))
* **connectors:** HTTP connector with request/response sources ([7e9949a](https://github.com/juancavallotti/octo/commit/7e9949a0e61d6a02e09eb5e945fee0f9b3288e81))
* **connectors:** make noop a source provider ([b6cdd82](https://github.com/juancavallotti/octo/commit/b6cdd82c8cd9871718beb1a53688cd1e2374c44f))
* **core:** add built-in processors and restructure runtime packages ([b783a19](https://github.com/juancavallotti/octo/commit/b783a1975947f3a488ca644ddb0de00610a463c0))
* **core:** add CEL expression engine and named-processor ref resolution ([a759a96](https://github.com/juancavallotti/octo/commit/a759a96424e90880c8393eda2195af4c2537eb8b))
* **core:** add flow composition with scope and fork blocks ([80c482d](https://github.com/juancavallotti/octo/commit/80c482dce71ba51026c01ce5b5b858c015c97f48))
* **core:** add flow-event pub/sub bus ([82e9b51](https://github.com/juancavallotti/octo/commit/82e9b5104776a46eef4688790124ca29f4f50c35))
* **core:** add message processor and block abstractions ([04b86b6](https://github.com/juancavallotti/octo/commit/04b86b60d78e4ba08e417cdf1c93797d950bd6e8))
* **core:** add message source contract and source provider ([cd657bf](https://github.com/juancavallotti/octo/commit/cd657bf1fd86cf81235bd766a7ab62b6a4b704c4))
* **core:** add per-flow worker pool execution ([87106d3](https://github.com/juancavallotti/octo/commit/87106d379a4649e3e0a75c962354979f68bf34a0))
* **core:** add registry and runtime service ([57f9adb](https://github.com/juancavallotti/octo/commit/57f9adb9687409fa1a716df382800c8383f965e1))
* **core:** add registry for built-in leaf blocks ([41127a4](https://github.com/juancavallotti/octo/commit/41127a471d116ddfb5954c2b2ef18c2edb5c9c91))
* **core:** build and run flows in the service lifecycle ([8eda96f](https://github.com/juancavallotti/octo/commit/8eda96fd8796196117b5807dac4ab3389feaa888))
* **core:** built-in processors and runtime package restructure ([3fb8d42](https://github.com/juancavallotti/octo/commit/3fb8d42807ecaff300d14237f3c23d8249437f1f))
* **core:** hybrid execution model with a shared flow pool and concurrent fork ([83f9fc1](https://github.com/juancavallotti/octo/commit/83f9fc1dbe5289184d0785dd7be11b259b7d991f))
* **core:** let blocks resolve connectors, add shared level parsing ([d6c2f2d](https://github.com/juancavallotti/octo/commit/d6c2f2df6b26ef1056f2597854d17684ef777e92))
* logging & cron processors with CEL expressions and named configs ([1c12a3c](https://github.com/juancavallotti/octo/commit/1c12a3cb491039f9d5893b9e21ab61c682be1173))
* processing pipeline runtime with hybrid SEDA/single-threaded execution ([0607e36](https://github.com/juancavallotti/octo/commit/0607e36a133d9455cab37cc7e2d3ffe1115f261c))
* **processors:** add log processor module ([1e1638a](https://github.com/juancavallotti/octo/commit/1e1638a8054851b29db3c9f6b53661bbd147c350))
* **processors:** bind the log block to a logger ([d2a5b16](https://github.com/juancavallotti/octo/commit/d2a5b1609cd4c57d6f4a9f5652af765cf8ad9e5b))
* **tooling:** add interactive new-connector task ([ca4fb70](https://github.com/juancavallotti/octo/commit/ca4fb7068495c6e011a37b49b023748cb0466a6e))
* **tooling:** add interactive new-connector task ([fd70239](https://github.com/juancavallotti/octo/commit/fd70239fedd74fee56533e5ad00d9de5b0c28ed5))
* **types:** add first-class Message and Variables types ([3933811](https://github.com/juancavallotti/octo/commit/39338118609918651741b68e578d1310c44aef86))
* **types:** add flow lifecycle event types ([8df1388](https://github.com/juancavallotti/octo/commit/8df1388f00a8720385da8b033885fc9607882a5a))
* **types:** add Message.Clone for concurrent fork branches ([7f2a1e9](https://github.com/juancavallotti/octo/commit/7f2a1e9854573d82965d50ccd5c2e5f7d06f9a17))
* **types:** add recursive flow, source, and block config ([1b81af7](https://github.com/juancavallotti/octo/commit/1b81af7c32ddeaf813e6cfdc1843ea9bdde76733))
* **types:** add Settings type, named processor configs, and block ref ([d303a2d](https://github.com/juancavallotti/octo/commit/d303a2d8e5a87d9c18283cf9bb8753ff18323e4f))


### Bug Fixes

* **cli:** add replace for transitive types module and commit go.sum ([3eaee89](https://github.com/juancavallotti/octo/commit/3eaee89306a7032a68110c08262ae2cd0eed92a5))
* **lint:** resolve golangci-lint failures in CI validate ([09a7656](https://github.com/juancavallotti/octo/commit/09a7656fb58fe328b025f9caba12de21f904759d))
* **lint:** satisfy golangci-lint in cli and config ([6ff5a43](https://github.com/juancavallotti/octo/commit/6ff5a43ec36d23ea0dc19c23b69e4c288f19dfda))
* **lint:** suppress ireturn on mustBuild test helper ([b4301bb](https://github.com/juancavallotti/octo/commit/b4301bbb4788d116af285b6ec094ae7443b05722))


### Documentation

* allow atomic autonomous commits, gate only on push ([5e249f7](https://github.com/juancavallotti/octo/commit/5e249f7902343c52ab2f4c419f7fe30fdf0ee29e))
* document the processing pipeline building blocks ([91db86d](https://github.com/juancavallotti/octo/commit/91db86d18eabb005bbb3d3ca760f5c80ec0771ce))
* expand Go coding standards and commit/review policy ([2d86ca0](https://github.com/juancavallotti/octo/commit/2d86ca05f9fd923036440ea288ac63e5b15ecb30))
* finalize the composite execution model and refactoring policy ([457da1e](https://github.com/juancavallotti/octo/commit/457da1e40c99cef9747d467ba5508624d3161fd0))
* GitHub Pages site, ready banner, and release-please version sync ([1dc1619](https://github.com/juancavallotti/octo/commit/1dc1619ee2df248d08402ddc28942ad38739711f))
* **repo:** add governance and automation baseline ([ab1ba8c](https://github.com/juancavallotti/octo/commit/ab1ba8c64b5cd3125315532d10ca2cdc71507721))
* **samples:** add flow-to-flow HTTP sample ([5390f01](https://github.com/juancavallotti/octo/commit/5390f01a188af3aabfc7e2bf9eed29257e5b3fe7))
* **site:** add GitHub Pages landing page with diagrams and samples ([4a7d7e5](https://github.com/juancavallotti/octo/commit/4a7d7e5e3f4d132463f4bb4251d15a0c9722c8fd))

# Changelog

## [0.36.0](https://github.com/getsphericon/sphericon/compare/v0.35.0...v0.36.0) (2027-01-02)


### ⚠ BREAKING CHANGES

* **contacts:** Visitors with no Contact last seen more than 13 months ago are deleted for good with their Events, in every Workspace, from the first 02:00 UTC after the Upgrade on. Upgrade: back up the database first if you need that history. To keep it longer, set a period of 25 months in Settings, Privacy and consent of each Workspace before that hour.
* **contract:** a credential in `authorization`, `config.values`, `inbound.values` or the reception's `settings` is refused. Upgrade: send it in `secrets`, and the plain fields of an account in `authorization.values`.

### Features

* **broadcasts:** send a digest of a feed as a Broadcast series ([#4589](https://github.com/getsphericon/sphericon/issues/4589)) ([581d188](https://github.com/getsphericon/sphericon/commit/581d188d1b478e34c6a46834f26c2300a8d233b5))
* **contacts:** delete the Visitors nobody identified after a period the Workspace sets ([#4594](https://github.com/getsphericon/sphericon/issues/4594)) ([88cd853](https://github.com/getsphericon/sphericon/commit/88cd85345a4b8935add93a9ff859a024599ed784))
* **contract:** mark the credentials with `[@secret](https://github.com/secret)`, and take a Provider's secrets apart ([#4583](https://github.com/getsphericon/sphericon/issues/4583)) ([babd1fa](https://github.com/getsphericon/sphericon/commit/babd1fa81451088963f8e8add10868f0b18ea691))
* **tracker:** hand a Visitor over between the Workspace's sites on different domains ([#4585](https://github.com/getsphericon/sphericon/issues/4585)) ([4a0c31c](https://github.com/getsphericon/sphericon/commit/4a0c31c9d58e81917c764b90500e7c00a87c2eba))


### Bug Fixes

* **dev:** keep other projects' databases in worktrees:gc ([6879d48](https://github.com/getsphericon/sphericon/commit/6879d48d7d9f33219cb04b19b7fc759a08e7c745))
* **dev:** start the contract server's database first, and seed its mail port ([#4626](https://github.com/getsphericon/sphericon/issues/4626)) ([1add9f5](https://github.com/getsphericon/sphericon/commit/1add9f5d58a6f7f9f7dded80fb2086f83a88e548))
* **whatsapp:** refuse an answer without its list ([#4623](https://github.com/getsphericon/sphericon/issues/4623)) ([5d23e04](https://github.com/getsphericon/sphericon/commit/5d23e0407a88081fea3bf1c5195adb727ee1357a))

## [0.35.0](https://github.com/getsphericon/sphericon/compare/v0.34.0...v0.35.0) (2027-01-01)


### ⚠ BREAKING CHANGES

* **contacts:** Created via no longer lists instance. Upgrade: none.
* **workspaces:** a release before v0.33.0 does not run on this database schema any more. Upgrade: from a release older than v0.33.0 install v0.33.0 first, which `sphericon upgrade` does by itself.

### Features

* **ad-spend:** undo a whole file of ad spend at once ([#4525](https://github.com/getsphericon/sphericon/issues/4525)) ([56106bd](https://github.com/getsphericon/sphericon/commit/56106bd13a029b0d3945e6b22a9ef82ce323e515)), refs [#4428](https://github.com/getsphericon/sphericon/issues/4428)
* **contacts:** make the Instance's Users ordinary Contacts of the Activity Workspace ([#4554](https://github.com/getsphericon/sphericon/issues/4554)) ([84e1148](https://github.com/getsphericon/sphericon/commit/84e114832092b05ebc7f99d5ea5e0df629d61b89))
* **tracker:** let a site mask the paths of the addresses it sends ([#4582](https://github.com/getsphericon/sphericon/issues/4582)) ([8533653](https://github.com/getsphericon/sphericon/commit/8533653dfb0fc5772b16a2b39515f7cd9f29ad14))


### Bug Fixes

* **contacts:** keep the last name of a Contact that becomes a User's ([#4562](https://github.com/getsphericon/sphericon/issues/4562)) ([593b8b0](https://github.com/getsphericon/sphericon/commit/593b8b07bb6f9399756a66677476ad6d3b4b426e))
* **forms:** refuse to delete the Sending domain a live form's confirmation email goes out from ([#4523](https://github.com/getsphericon/sphericon/issues/4523)) ([79fd213](https://github.com/getsphericon/sphericon/commit/79fd213ebae13ca2c3bd866ac12ee69ce4e07ecf))
* rebuild the committed tracker script and have CI compare the scripts with their source ([#4580](https://github.com/getsphericon/sphericon/issues/4580)) ([7446f86](https://github.com/getsphericon/sphericon/commit/7446f8608fffd32cf6e737a83a0cad4d6af4914e)), refs [#4497](https://github.com/getsphericon/sphericon/issues/4497)
* **tracking:** let a development build verify a Tracking domain on loopback ([#4566](https://github.com/getsphericon/sphericon/issues/4566)) ([ae8cac1](https://github.com/getsphericon/sphericon/commit/ae8cac1a67e9bbeaf9d93579e2b78d30da541611))
* **warehouse-feeds:** leave a later release's tables alone when the interval changes ([#4581](https://github.com/getsphericon/sphericon/issues/4581)) ([2bf294f](https://github.com/getsphericon/sphericon/commit/2bf294f368506281b90b5acc84ed7f13ecaa7444))


### Performance Improvements

* **providers:** compile a manifest's setup schemas once ([#4573](https://github.com/getsphericon/sphericon/issues/4573)) ([ea14bbe](https://github.com/getsphericon/sphericon/commit/ea14bbea78bd31ee42605ead47dd5722db394047))


### Code Refactoring

* **workspaces:** drop the column of confirmed opt-in ([#4537](https://github.com/getsphericon/sphericon/issues/4537)) ([e187d5c](https://github.com/getsphericon/sphericon/commit/e187d5cca1aaf831b24fa1d257cd30d57f353a36))

## [0.34.0](https://github.com/getsphericon/sphericon/compare/v0.33.0...v0.34.0) (2027-01-01)


### ⚠ BREAKING CHANGES

* **workspaces:** Broadcasts and Automations send email only to verified addresses in every workspace, new and existing, so people whose address nobody verified get no marketing email after the upgrade. Transactional email is not affected. People who pressed Confirm in a confirmation email before 0.33.0 are not verified by it. Where a confirmation email is set up, a live form that asks for an email now sends it on each submit, and the person gets marketing email, and has the tracking permission recorded, only after pressing Confirm. A workspace with a published form that asks for an email and with no confirmation email set up on a verified sending domain keeps the rule off, and Needs attention says what to set up there. Upgrade: to bring over a list whose addresses you know are verified, send `emailVerified: true` with `email` from your server through the API, or import a CSV file and say that its addresses are verified. For the subscribers of a connected service, an owner or admin can vouch for the connection. Contacts can also be sent a confirmation request. To go on mailing unverified addresses, turn off "Send marketing email only to verified addresses" in the workspace's settings, Privacy and consent. A workspace that had turned the rule off before the upgrade has to turn it off again.
* the browser app reports no errors to a Sentry-compatible service. Upgrade: remove SPHERICON_SENTRY_DSN, which is no longer read

### Features

* **api:** derive console read behavior and mock checks from TypeSpec contracts ([9544c76](https://github.com/getsphericon/sphericon/commit/9544c76c580d348b07056aee7173c9c1b5c8eaad))
* **broadcasts:** say in the review who is left out as unverified ([#4494](https://github.com/getsphericon/sphericon/issues/4494)) ([eb67290](https://github.com/getsphericon/sphericon/commit/eb672900ffc5de897274210a3dd1732d021cf823))
* **connections:** verify an address on a click a connected service recorded ([#4501](https://github.com/getsphericon/sphericon/issues/4501)) ([3e21c11](https://github.com/getsphericon/sphericon/commit/3e21c11953f2349562bce5ef3cd44cd0d5fa44d4))
* **contacts:** explain a Verified address in the setup and in the answer of a write ([#4502](https://github.com/getsphericon/sphericon/issues/4502)) ([d7967a9](https://github.com/getsphericon/sphericon/commit/d7967a9a070cc83ff5b00141e86f03c05304e504))
* **forms:** tell the visitor to check the inbox while the verified address switch is on ([#4500](https://github.com/getsphericon/sphericon/issues/4500)) ([0a2d59f](https://github.com/getsphericon/sphericon/commit/0a2d59fa9c906ca0d49911f6b5159d4879351ec3))
* **warehouse:** put ad spend and the Sources of a Contact in a Warehouse feed ([#4506](https://github.com/getsphericon/sphericon/issues/4506)) ([20905d6](https://github.com/getsphericon/sphericon/commit/20905d6048a948191c28c9d9463d3afdaa4ce90c)), refs [#4398](https://github.com/getsphericon/sphericon/issues/4398)
* **workspaces:** send marketing email only to a verified address by default ([#4518](https://github.com/getsphericon/sphericon/issues/4518)) ([6cfe4dc](https://github.com/getsphericon/sphericon/commit/6cfe4dc2be1cd1112d2b0fee83e4ecc0800dbb2f))


### Bug Fixes

* a write that succeeds after the person left a page does not pull them back ([#4521](https://github.com/getsphericon/sphericon/issues/4521)) ([2fd5f30](https://github.com/getsphericon/sphericon/commit/2fd5f301cb3ba3a6c3b940eac8bf5c5c0c6aeefa))
* call the web interface the frontend, not the console ([#4508](https://github.com/getsphericon/sphericon/issues/4508)) ([35da7a8](https://github.com/getsphericon/sphericon/commit/35da7a8e9b1b15abf587d1a0e3174735dc270c40))
* show a failed load and a late refusal, and leave the person where they went ([#4520](https://github.com/getsphericon/sphericon/issues/4520)) ([a5768b6](https://github.com/getsphericon/sphericon/commit/a5768b6741bb7deeaf9482c01a7f81e5dd7427d1))
* **warehouse:** leave a table of a later release alone in a Warehouse feed ([#4507](https://github.com/getsphericon/sphericon/issues/4507)) ([30c8419](https://github.com/getsphericon/sphericon/commit/30c8419fbe89474d12bd335514ae685ee14097cb))


### Code Refactoring

* remove Sentry from the app and the dev stack ([#4513](https://github.com/getsphericon/sphericon/issues/4513)) ([388cb1a](https://github.com/getsphericon/sphericon/commit/388cb1a333a67cec98486b47e2796a763aa02ac9))

## [0.33.0](https://github.com/getsphericon/sphericon/compare/v0.32.0...v0.33.0) (2026-12-31)


### ⚠ BREAKING CHANGES

* **contacts:** a workspace that required confirmed opt-in has the verified address rule on after the upgrade, and people who pressed Confirm before it are not verified, so they get no marketing email until they are. In the API `requireConfirmedOptIn` is now `requireVerifiedAddress`, the provenance `grandfathered` is gone, and `ChannelState` and `SkippedReason` have new members. Upgrade: in each workspace that required confirmed opt-in, verify those people by a new confirmation request, by a CSV import that says their addresses are verified, or by `emailVerified: true` sent with `email` from your server; or turn the rule off in the workspace settings, which also mails the people confirmed opt-in held back.

### Features

* **analytics:** give the link suffix of each ad platform and show tagged visits ([#4488](https://github.com/getsphericon/sphericon/issues/4488)) ([b2ffe83](https://github.com/getsphericon/sphericon/commit/b2ffe8304a146ee8f44b5edb4d7a9e40665ecb77)), refs [#4393](https://github.com/getsphericon/sphericon/issues/4393)
* **analytics:** read the ad spend of a Connection of an ad platform ([#4481](https://github.com/getsphericon/sphericon/issues/4481)) ([5ae59da](https://github.com/getsphericon/sphericon/commit/5ae59dad91b313967d820e27906f53d64e9320d4)), refs [#4396](https://github.com/getsphericon/sphericon/issues/4396)
* **analytics:** report what each campaign cost and brought ([#4491](https://github.com/getsphericon/sphericon/issues/4491)) ([2a31c0b](https://github.com/getsphericon/sphericon/commit/2a31c0bf6b7c6fa72cc963568dfafde003759d9a)), refs [#4397](https://github.com/getsphericon/sphericon/issues/4397)
* **connections:** an Owner vouches for the subscribers of a Connection ([#4492](https://github.com/getsphericon/sphericon/issues/4492)) ([6973113](https://github.com/getsphericon/sphericon/commit/6973113348b76cab295814865f6d42e9eb90a46d))
* **contacts:** a Contact keeps its first and its last source ([#4430](https://github.com/getsphericon/sphericon/issues/4430)) ([acbaf33](https://github.com/getsphericon/sphericon/commit/acbaf3300a26d7f182568b5e9995fb07d657cc83))
* **contacts:** a CSV import says which addresses are verified ([#4486](https://github.com/getsphericon/sphericon/issues/4486)) ([5fa3a38](https://github.com/getsphericon/sphericon/commit/5fa3a384b533220aadb700f893fc737740075405))
* **contacts:** count a CRM's won deals as Orders ([#4435](https://github.com/getsphericon/sphericon/issues/4435)) ([525fc3d](https://github.com/getsphericon/sphericon/commit/525fc3d8da514b0c81c630731afb157cfb74424d)), refs [#4394](https://github.com/getsphericon/sphericon/issues/4394)
* **contacts:** merge two contacts from a confirmed preview ([#4475](https://github.com/getsphericon/sphericon/issues/4475)) ([bd6ef98](https://github.com/getsphericon/sphericon/commit/bd6ef985abca2ff41da2162d8253886326f5b13c))
* **contacts:** restore WhatsApp sources by preference link or START ([#4472](https://github.com/getsphericon/sphericon/issues/4472)) ([a355fd3](https://github.com/getsphericon/sphericon/commit/a355fd3fa568832b1a67c678f39222c465f08d6f))
* **contacts:** send marketing email only to a Verified address, by one switch of the Workspace ([#4490](https://github.com/getsphericon/sphericon/issues/4490)) ([54cfe73](https://github.com/getsphericon/sphericon/commit/54cfe735e3033e2efc989c114c7d5294472e32f5))
* **contacts:** the person's click verifies the address ([#4483](https://github.com/getsphericon/sphericon/issues/4483)) ([5416ed2](https://github.com/getsphericon/sphericon/commit/5416ed2f7e9a163aab0ea5a13f1a069011f399f4))
* **forms:** send the confirmation email from a form that asks for an email, and require it set up ([#4495](https://github.com/getsphericon/sphericon/issues/4495)) ([02be548](https://github.com/getsphericon/sphericon/commit/02be548c8bfd4bf4839ba23e26049d5fa68882b8))
* **forms:** show captured revenue and report by version and device ([#4476](https://github.com/getsphericon/sphericon/issues/4476)) ([cffc783](https://github.com/getsphericon/sphericon/commit/cffc78362cbffa941e1ce4661242f710c2a7e391))
* **messaging:** sign Feedback-ID or pass opaque inputs to the provider ([#4473](https://github.com/getsphericon/sphericon/issues/4473)) ([33c19b4](https://github.com/getsphericon/sphericon/commit/33c19b40d0ba459b46f4be6d2cb3ec0898243408))
* **segments:** a Condition tests the first and the last source of a Contact ([#4489](https://github.com/getsphericon/sphericon/issues/4489)) ([ce02a7d](https://github.com/getsphericon/sphericon/commit/ce02a7d671bf353e271fd0e8bebf373342853ccc))


### Bug Fixes

* **analytics:** answer the review of the ad spend change ([#4480](https://github.com/getsphericon/sphericon/issues/4480)) ([49d7df2](https://github.com/getsphericon/sphericon/commit/49d7df26dc2c52a7c833c0f8ffbc3a654f96f1ac))
* **contacts:** keep an import's saved verification answer and who gave it as last read ([#4496](https://github.com/getsphericon/sphericon/issues/4496)) ([86a2dd7](https://github.com/getsphericon/sphericon/commit/86a2dd720c900087debacd9adee1b0e523a774fd))
* **identity:** hold users before membership and feed locks ([#4470](https://github.com/getsphericon/sphericon/issues/4470)) ([f706b27](https://github.com/getsphericon/sphericon/commit/f706b27acceede634d305026119a4882fd712349))
* **privacy:** leave another Contact's Events out of a Data export ([#4487](https://github.com/getsphericon/sphericon/issues/4487)) ([2a9d612](https://github.com/getsphericon/sphericon/commit/2a9d61232b3404b9464330c5dc9aa7eec66927d8))

## [0.32.0](https://github.com/getsphericon/sphericon/compare/v0.31.0...v0.32.0) (2026-12-31)


### ⚠ BREAKING CHANGES

* **providers:** the app calls only a remote executor of its own contract, also after 1.0. Upgrade: when a remote executor runs the providers, upgrade it together with the app, to the version of getsphericon/integrations in the release's go.mod. Until then its providers ask for an upgrade and their sends wait. Without a remote executor there is nothing to do.
* **automations:** EnrollmentExitReason no longer lists reply. The application never emitted this value. Upgrade: none

### Features

* **analytics:** keep ad spend by campaign and day ([#4423](https://github.com/getsphericon/sphericon/issues/4423)) ([6ed4794](https://github.com/getsphericon/sphericon/commit/6ed4794242ec647e7cf3251e8ff7b2085e0db551))
* **contacts:** a proven Identify verifies an address, a claim does not ([#4466](https://github.com/getsphericon/sphericon/issues/4466)) ([661b7b4](https://github.com/getsphericon/sphericon/commit/661b7b46620fde28c6e4fec89f5142a7e26e4892))
* **contacts:** email.verified is a System event and starts an Automation ([#4468](https://github.com/getsphericon/sphericon/issues/4468)) ([51154d4](https://github.com/getsphericon/sphericon/commit/51154d4109c253c22354b80cd9768b92314cabf8))
* **jobs:** report running age, recent discards and periodic successes ([98a7684](https://github.com/getsphericon/sphericon/commit/98a76847521dc990231e7ba2a72f96e2cbc51a3f))
* **providers:** name an account by one message and hold back a send to an executor of another contract ([#4467](https://github.com/getsphericon/sphericon/issues/4467)) ([a0bd595](https://github.com/getsphericon/sphericon/commit/a0bd595a79583fa0fa1075053790957b319edfff))


### Bug Fixes

* **api:** log a request body its client did not finish sending as a hang-up ([#4455](https://github.com/getsphericon/sphericon/issues/4455)) ([15edf8c](https://github.com/getsphericon/sphericon/commit/15edf8cf6a7faa8e8e6bf6f469d15cc987b32b90))
* **contacts:** omit taken keys when a vouched upsert fills missing addresses ([#4478](https://github.com/getsphericon/sphericon/issues/4478)) ([a9e0cd9](https://github.com/getsphericon/sphericon/commit/a9e0cd97b144bfe404041cbdba3272fba174094c))
* **contacts:** preserve exact custom field numbers across writes and exports ([#4471](https://github.com/getsphericon/sphericon/issues/4471)) ([b4be4b2](https://github.com/getsphericon/sphericon/commit/b4be4b2a018537db7d03edabb14d6a63e191a2d1))
* **sending:** verify the effective From under the workspace lock ([#4474](https://github.com/getsphericon/sphericon/issues/4474)) ([948cc2b](https://github.com/getsphericon/sphericon/commit/948cc2b32d3b3b8682e9eeccf4be874548e4c8ae))


### Code Refactoring

* **automations:** remove reply from enrollment exit reasons ([#4479](https://github.com/getsphericon/sphericon/issues/4479)) ([d306f6d](https://github.com/getsphericon/sphericon/commit/d306f6d2164eba129691001981a88de157eccd39)), refs [#4461](https://github.com/getsphericon/sphericon/issues/4461)

## [0.31.0](https://github.com/getsphericon/sphericon/compare/v0.30.2...v0.31.0) (2026-12-31)


### ⚠ BREAKING CHANGES

* **warehouse:** the contacts table of a Warehouse feed has created_via in place of source, with the same values. Change the queries and reports that read source. Upgrade: start the Warehouse feed of each Connection over, in the console or by the API, once the release runs. Until then created_via is empty for every Contact not changed since. In PostgreSQL the column source stays and is no longer written; in ClickHouse it goes with the start over.
* **contacts:** a Contact's source is createdVia in the contracts, the CSV export and contact.created. Change API clients and webhook receivers. Upgrade: make again under createdVia every filter on source of the contact.created Event, in Segments, Rules, Results and in the triggers, goals, exits and waits of Automations. Until then a Rule with one fails alone, but one Automation trigger with it stops every Automation that contact.created starts in the Workspace, and one Result matcher stops the crediting of contact.created for every Result on it. Events recorded before keep source.

### Features

* **account:** fold the authenticator's setup key and show when a Passkey was added ([#4452](https://github.com/getsphericon/sphericon/issues/4452)) ([cd1d7c2](https://github.com/getsphericon/sphericon/commit/cd1d7c27f1f782099398fc3352faa025911b8c51))
* **broadcasts:** show a Split test's Results by Variant ([#4434](https://github.com/getsphericon/sphericon/issues/4434)) ([1acefa5](https://github.com/getsphericon/sphericon/commit/1acefa5bc81dc1add07a17c343baf27af6b8e404))
* **broadcasts:** split test a Broadcast's Variants and send the Winner to the rest ([#4381](https://github.com/getsphericon/sphericon/issues/4381)) ([2c85c60](https://github.com/getsphericon/sphericon/commit/2c85c60f583f39c469d024e08b94b281c58d977d))
* **connections:** take integrations with Usedesk, and name its executor and warehouse packages ([#4427](https://github.com/getsphericon/sphericon/issues/4427)) ([88488e9](https://github.com/getsphericon/sphericon/commit/88488e9395a7c78cb1a75286030695cb7510205d))
* **contacts:** rename a Contact's source to Created via ([#4418](https://github.com/getsphericon/sphericon/issues/4418)) ([b3ff171](https://github.com/getsphericon/sphericon/commit/b3ff171832be6ae863114eb761e733e4d51ce257))
* **contacts:** the customer's server says an email address is verified ([#4431](https://github.com/getsphericon/sphericon/issues/4431)) ([93dc351](https://github.com/getsphericon/sphericon/commit/93dc35175b126b81773a95218bdba6544d4fbac4))
* **integrations:** make the catalog a tab beside the services in use ([#4420](https://github.com/getsphericon/sphericon/issues/4420)) ([8a162a8](https://github.com/getsphericon/sphericon/commit/8a162a8037822502893fe0303f73e7471323a42f))
* **tracking:** record the start of a visit from the tracker and an Event source's pages ([#4417](https://github.com/getsphericon/sphericon/issues/4417)) ([7c548d9](https://github.com/getsphericon/sphericon/commit/7c548d96372ca2a4b2edf3fd3136f44d25c1550c))
* **warehouse:** name a Contact's Created via created_via in a Warehouse feed ([#4449](https://github.com/getsphericon/sphericon/issues/4449)) ([ce3c1f2](https://github.com/getsphericon/sphericon/commit/ce3c1f2cd78c6937aa7027966715050cf2e174f0))


### Bug Fixes

* **forms:** tell the password manager whose password a form asks for ([9f57b53](https://github.com/getsphericon/sphericon/commit/9f57b5312ecc62e96145f4a5e73bb2ec3a14eaaa))
* **identity:** lock the User row first when a link is undone and a Second factor is reset ([#4421](https://github.com/getsphericon/sphericon/issues/4421)) ([32a312b](https://github.com/getsphericon/sphericon/commit/32a312b1d4ccef300c10c7b2febc10f328b4c0c7))
* **oauth:** ask for a new proof of identity on the consent screen instead of blaming the role ([#4422](https://github.com/getsphericon/sphericon/issues/4422)) ([f50ad53](https://github.com/getsphericon/sphericon/commit/f50ad5350610ab74d5d640bc30fc043eee0ae7f3))
* **orchestration:** keep every digit of an Event's numbers in Rules and Automations ([#4374](https://github.com/getsphericon/sphericon/issues/4374)) ([#4433](https://github.com/getsphericon/sphericon/issues/4433)) ([1ed6fa0](https://github.com/getsphericon/sphericon/commit/1ed6fa0de863a3a812ff76f2e9372a4244feae2c))

## [0.30.2](https://github.com/getsphericon/sphericon/compare/v0.30.1...v0.30.2) (2026-12-30)


### Bug Fixes

* **console:** answer an unknown address under a list with a whole not-found page ([#4378](https://github.com/getsphericon/sphericon/issues/4378)) ([bea3601](https://github.com/getsphericon/sphericon/commit/bea3601a61c6ddd7b6e26e8816b758471f20a0fd))
* **contacts:** keep the digits of numbers in the Events an Erasure rewrites ([#4377](https://github.com/getsphericon/sphericon/issues/4377)) ([7ede66e](https://github.com/getsphericon/sphericon/commit/7ede66ed0f4ea7cb0f37cf3ea86a911e9094b998)), refs [#4349](https://github.com/getsphericon/sphericon/issues/4349)
* **identity:** ask the invitations module whether a pending sign-up's Invitation still admits ([#4375](https://github.com/getsphericon/sphericon/issues/4375)) ([949e2fe](https://github.com/getsphericon/sphericon/commit/949e2fe01653952d26bf600921afcda3c754d067))
* **identity:** read the User and the Membership again where an unlink and a Personal token are written ([#4376](https://github.com/getsphericon/sphericon/issues/4376)) ([71e384b](https://github.com/getsphericon/sphericon/commit/71e384b26c82640ce72b0e1ee68791ab812da4a2))
* **identity:** refuse a step of an ended session with 401, and let a Second factor reset wait its turn ([#4386](https://github.com/getsphericon/sphericon/issues/4386)) ([67cba30](https://github.com/getsphericon/sphericon/commit/67cba306f37b12a2830134700560bbfd3fe52700))
* **integrations:** say what a service is used for, what needs setup, and what is an input ([#4379](https://github.com/getsphericon/sphericon/issues/4379)) ([716c315](https://github.com/getsphericon/sphericon/commit/716c3156746bcb378dcee8b5793a1970ca4b3b28))

## [0.30.1](https://github.com/getsphericon/sphericon/compare/v0.30.0...v0.30.1) (2026-12-30)


### Features

* **connections:** copy a Workspace's data into the customer's own database ([#4330](https://github.com/getsphericon/sphericon/issues/4330)) ([56aa590](https://github.com/getsphericon/sphericon/commit/56aa59098f49c9de534555102958cc68080fcaa5))
* **connections:** take the ClickHouse feed in, and name what its check found ([#4371](https://github.com/getsphericon/sphericon/issues/4371)) ([c144472](https://github.com/getsphericon/sphericon/commit/c14447293af5b51cd9b56c326b5308073f506574))
* **console:** group the settings and give each section of General its page ([#4366](https://github.com/getsphericon/sphericon/issues/4366)) ([ebc0d20](https://github.com/getsphericon/sphericon/commit/ebc0d2016edab94ba947b3b351e67e483c567120))
* **console:** group the settings, and give each section of General its page ([ebc0d20](https://github.com/getsphericon/sphericon/commit/ebc0d2016edab94ba947b3b351e67e483c567120))
* **console:** one place for each thing in the menu and in Analytics ([#4364](https://github.com/getsphericon/sphericon/issues/4364)) ([118e2d8](https://github.com/getsphericon/sphericon/commit/118e2d882da6e5caad1147a13a51acac896b503c))
* **integrations:** one section for every service that does not send, and one page for its Connection ([#4347](https://github.com/getsphericon/sphericon/issues/4347)) ([0220fba](https://github.com/getsphericon/sphericon/commit/0220fba9295b9071d9e3f6c63fdd94cfa54da1c6))
* **onsite:** add and edit banners and every Format of an On-site form in the console ([#4365](https://github.com/getsphericon/sphericon/issues/4365)) ([f2cec62](https://github.com/getsphericon/sphericon/commit/f2cec62297d522681f400f7c5594eed5846049a6))


### Bug Fixes

* **connections:** apply the subscriptions again once the credentials are replaced ([#4351](https://github.com/getsphericon/sphericon/issues/4351)) ([62b3cfe](https://github.com/getsphericon/sphericon/commit/62b3cfed24bb1567e0e2e437f7833ac29108e44d)), refs [#4350](https://github.com/getsphericon/sphericon/issues/4350)
* **insights:** keep a Warehouse feed going after a killed process, and take PostgreSQL in ([#4372](https://github.com/getsphericon/sphericon/issues/4372)) ([1be89ea](https://github.com/getsphericon/sphericon/commit/1be89ea7faee12429c36cfb4cebda938b56e198c))
* **insights:** say what keeps a Warehouse feed from being turned on or loaded ([#4373](https://github.com/getsphericon/sphericon/issues/4373)) ([0673e7a](https://github.com/getsphericon/sphericon/commit/0673e7afd3a9493bbb56c7dd6af6d086b90ba411))
* **notifies:** print the contact's email in a notice as inert text ([#4362](https://github.com/getsphericon/sphericon/issues/4362)) ([fab3e39](https://github.com/getsphericon/sphericon/commit/fab3e390732ef0fd9bd9d1c1131e95109eb1dd76))
* **sending:** render a Custom field whose key has dots in a message ([#4359](https://github.com/getsphericon/sphericon/issues/4359)) ([d0105ad](https://github.com/getsphericon/sphericon/commit/d0105adeb7da229aaff2a726c84a914859c4a9e4)), refs [#4352](https://github.com/getsphericon/sphericon/issues/4352)

## [0.30.0](https://github.com/getsphericon/sphericon/compare/v0.29.1...v0.30.0) (2026-12-30)


### ⚠ BREAKING CHANGES

* **integrations:** PATCH /integrations/{integrationId} and the MCP tool of it answer 409 to a config that names another, paused Connection. Upgrade: resume the Connection before moving a sender to it.
* **connections:** a Connection of /api and the MCP tools no longer has needsAttention and has status instead. Upgrade: in a client of /api that reads needsAttention, read status; needs_attention, settings_unusable, provider_stopped and provider_refused ask for a look, paused and working do not.
* **events:** the list of Events takes occurredAfter and occurredBefore, not createdAfter and createdBefore. Upgrade: in a client of /api that filters Events by createdAfter or createdBefore, send occurredAfter and occurredBefore; the old names are ignored, and the list comes back unfiltered.

### Features

* **audit:** declare the Audit log's actions once in the core ([#4274](https://github.com/getsphericon/sphericon/issues/4274)) ([13f4b0d](https://github.com/getsphericon/sphericon/commit/13f4b0d520cfeea235836b71f3048ecdd0792fa4))
* **automations:** give the steps that send a queue of their own ([#4239](https://github.com/getsphericon/sphericon/issues/4239)) ([cf97f80](https://github.com/getsphericon/sphericon/commit/cf97f8025eacf1d3b058a0562c7b338777e248bb))
* **automations:** queue a few sends of each account and keep the rest waiting on the Enrollment ([#4327](https://github.com/getsphericon/sphericon/issues/4327)) ([546a020](https://github.com/getsphericon/sphericon/commit/546a020ea6f00e6d921c452c55cc00900c670b08))
* **broadcasts:** show a broadcast's audience under its name in the list ([f5a15a5](https://github.com/getsphericon/sphericon/commit/f5a15a506f6abd5334684130c600099ffb005e03))
* **connections:** authorize a Connection's account in one module ([#4301](https://github.com/getsphericon/sphericon/issues/4301)) ([ccf7c9a](https://github.com/getsphericon/sphericon/commit/ccf7c9aeb2a5b0d1d4e5b9c820ae2f1c0a3d90db))
* **connections:** connect and check an account by one rule of its manifest ([#4344](https://github.com/getsphericon/sphericon/issues/4344)) ([994ecf8](https://github.com/getsphericon/sphericon/commit/994ecf83c7e26c4a9d4726509a57f6edd4bd4ee9))
* **connections:** give a Connection one status, decided by the server ([#4298](https://github.com/getsphericon/sphericon/issues/4298)) ([ee0eb06](https://github.com/getsphericon/sphericon/commit/ee0eb0618341af1663e63c2e5eb25f650ffe53ca)), refs [#4203](https://github.com/getsphericon/sphericon/issues/4203)
* **connections:** say on which channels an account takes a new sender, or why on none ([#4276](https://github.com/getsphericon/sphericon/issues/4276)) ([6674145](https://github.com/getsphericon/sphericon/commit/6674145428b44cc9f509d8e3f8443b1ec6f504e2))
* **connections:** say why a Data source needs attention ([#4311](https://github.com/getsphericon/sphericon/issues/4311)) ([e788baa](https://github.com/getsphericon/sphericon/commit/e788baa575f0256e3e4fcfd34aa87dcb564c44de))
* **contacts:** edit a contact's custom fields in the console ([#4250](https://github.com/getsphericon/sphericon/issues/4250)) ([63305ac](https://github.com/getsphericon/sphericon/commit/63305ac6619b74e5741395f3634991d89a8e78bd)), refs [#4241](https://github.com/getsphericon/sphericon/issues/4241)
* **contacts:** name what a Business event's claim of a person left out ([#4272](https://github.com/getsphericon/sphericon/issues/4272)) ([a103c99](https://github.com/getsphericon/sphericon/commit/a103c9971f901719cac62ce1b1e6abd48e7de8dd))
* **contacts:** show a contact's messages, segments and automations ([#4251](https://github.com/getsphericon/sphericon/issues/4251)) ([f249231](https://github.com/getsphericon/sphericon/commit/f249231f01fb3a2f2cb4336161788fbab26d1773)), refs [#4242](https://github.com/getsphericon/sphericon/issues/4242)
* **contacts:** show first whether a contact can be written to ([#4231](https://github.com/getsphericon/sphericon/issues/4231)) ([644e7a9](https://github.com/getsphericon/sphericon/commit/644e7a93fb0c8a34d4a4de50d32dfdcc4de57741))
* **data-sources:** open an input and a Connection by their path on a platform's page ([#4278](https://github.com/getsphericon/sphericon/issues/4278)) ([a861347](https://github.com/getsphericon/sphericon/commit/a861347ac48a3a5af6d6be0117012377fc30f0a1))
* **dev:** run the dev stack in the saas Mode ([8a08297](https://github.com/getsphericon/sphericon/commit/8a08297dfef763949f3a7312fdf86fe244076468))
* **events:** order the Event log and a Contact's activity by when an Event happened ([#4236](https://github.com/getsphericon/sphericon/issues/4236)) ([9c347bd](https://github.com/getsphericon/sphericon/commit/9c347bd2069cbc74f69e6648bdbca1ac593c4a25))
* **integrations:** refuse a move of a sender to a paused Connection ([#4310](https://github.com/getsphericon/sphericon/issues/4310)) ([a72246e](https://github.com/getsphericon/sphericon/commit/a72246e24f7a10e9d44fd4a0b77ce55f7bbbc270))
* **preferences:** say what the person receives and keep one prominent action ([#4273](https://github.com/getsphericon/sphericon/issues/4273)) ([41a8270](https://github.com/getsphericon/sphericon/commit/41a82704f6085896c18ae822072fffae16b1046e))
* say in Live Events which traits of an Identify were left out ([#4237](https://github.com/getsphericon/sphericon/issues/4237)) ([8559ca4](https://github.com/getsphericon/sphericon/commit/8559ca4403d7c9488559a00d06b233b3c00cb0eb))
* **team:** show on the Access tab only what stays, and ask the rest when it matters ([185399e](https://github.com/getsphericon/sphericon/commit/185399e48dbd05ff5041d616cb5b7d35ab2da9e7))
* **webhooks:** keep, show and send in order the deliveries that wait ([#4299](https://github.com/getsphericon/sphericon/issues/4299)) ([0f73e10](https://github.com/getsphericon/sphericon/commit/0f73e108977a081eb30fb8fb23cf9514c935e72a))
* **webhooks:** let an endpoint leave out the changes of the API tokens it names ([#4331](https://github.com/getsphericon/sphericon/issues/4331)) ([270ddff](https://github.com/getsphericon/sphericon/commit/270ddff5568ee2e71f2bea0351b9b0fbd444ca7e))
* **webhooks:** say in every delivery what made the change ([#4332](https://github.com/getsphericon/sphericon/issues/4332)) ([ee6e61e](https://github.com/getsphericon/sphericon/commit/ee6e61e84c165fcdf7d2b03b5c9b4d8f4223cf3a))


### Bug Fixes

* **auth:** stop the verification mail from asking to set a password ([9254a30](https://github.com/getsphericon/sphericon/commit/9254a30c64db79cac327da438ba6760b6ab3994a))
* **ci:** fuzz every Fuzz target of the module, config included ([#4254](https://github.com/getsphericon/sphericon/issues/4254)) ([4c60ded](https://github.com/getsphericon/sphericon/commit/4c60ded954c8bced8d9246ad956ad4ebd028da4f))
* **connections:** offer the check of an account exactly where it is made ([#4319](https://github.com/getsphericon/sphericon/issues/4319)) ([7d50160](https://github.com/getsphericon/sphericon/commit/7d5016009a5e18e691e40c92844e4de241df888c)), refs [#4308](https://github.com/getsphericon/sphericon/issues/4308)
* **connections:** take the guide of a Provider from its manifest ([#4346](https://github.com/getsphericon/sphericon/issues/4346)) ([ef2e90a](https://github.com/getsphericon/sphericon/commit/ef2e90a1953dac9db073075565f5577e0a0be3a0))
* **console:** call what sends a sender, never an integration ([#4345](https://github.com/getsphericon/sphericon/issues/4345)) ([b13266f](https://github.com/getsphericon/sphericon/commit/b13266fa7f9f77cd3afc1142c09ee08f8f7fa226))
* **console:** keep the description under a page's title on one line ([5e7a101](https://github.com/getsphericon/sphericon/commit/5e7a1014fcdf275424aa5d79553de1b785771f8a))
* **contacts:** name a Business event's phone that is not text as left out ([#4309](https://github.com/getsphericon/sphericon/issues/4309)) ([51284bd](https://github.com/getsphericon/sphericon/commit/51284bddc0fc7f5e6927c2e87f86fda240ed2c9e))
* **contacts:** name an Identify's phone that is not text as left out in Live Events ([#4318](https://github.com/getsphericon/sphericon/issues/4318)) ([348a356](https://github.com/getsphericon/sphericon/commit/348a3564ca458cb8492f9464a47d7bc8ab7bda4f))
* **data-sources:** offer an Event source input the actions of its state ([#4296](https://github.com/getsphericon/sphericon/issues/4296)) ([e455705](https://github.com/getsphericon/sphericon/commit/e4557050fdba444e06f3d79ed12873baf834d85a)), refs [#4206](https://github.com/getsphericon/sphericon/issues/4206)
* **events:** select the Event log's period by when an Event happened ([#4261](https://github.com/getsphericon/sphericon/issues/4261)) ([a686e5f](https://github.com/getsphericon/sphericon/commit/a686e5fc0615b5699a4e2bdb2b4481568a94f9e6)), refs [#4247](https://github.com/getsphericon/sphericon/issues/4247)
* **forms:** keep a form's observations over a refresh of the configuration ([#4312](https://github.com/getsphericon/sphericon/issues/4312)) ([e0e84ee](https://github.com/getsphericon/sphericon/commit/e0e84eeacc965b9e42e3e33cda4bb11a1420eff6))
* **forms:** keep a Teaser's click and a form's close over a refresh of the configuration ([#4321](https://github.com/getsphericon/sphericon/issues/4321)) ([6a195a3](https://github.com/getsphericon/sphericon/commit/6a195a38431f3abe1066cb85f14bd0a81a43bb35))
* **forms:** name the Visitor of a form submitted during a refresh of the configuration ([#4326](https://github.com/getsphericon/sphericon/issues/4326)) ([6f15848](https://github.com/getsphericon/sphericon/commit/6f15848213c30096f5dbf8d5ffe3d422fdfa30d4)), refs [#4324](https://github.com/getsphericon/sphericon/issues/4324)
* **logging:** keep why a service a request needs did not answer ([#4329](https://github.com/getsphericon/sphericon/issues/4329)) ([322c834](https://github.com/getsphericon/sphericon/commit/322c834a7e5beb1b92e0e512cd6865e3b9250964))
* **logging:** log no fault when a client leaves while its answer is written ([#4322](https://github.com/getsphericon/sphericon/issues/4322)) ([dacfec9](https://github.com/getsphericon/sphericon/commit/dacfec934d4457cc49e5ebd0480008c2c9a73f1f))
* **logs:** drop the queue's own line of a failed job ([#4297](https://github.com/getsphericon/sphericon/issues/4297)) ([b1c952c](https://github.com/getsphericon/sphericon/commit/b1c952c8afe88fde6401a3ef0ebace650007caa0))
* **logs:** keep a customer's silent receiver out of the log ([#4252](https://github.com/getsphericon/sphericon/issues/4252)) ([bb704ec](https://github.com/getsphericon/sphericon/commit/bb704ec0bad4a513c7d534f6d5591ac842455a0f))
* **logs:** keep what is the customers' own out of the log ([#4227](https://github.com/getsphericon/sphericon/issues/4227)) ([3d72383](https://github.com/getsphericon/sphericon/commit/3d7238367642fd932f37f15a5c32ec0830dc1a59))
* **orders:** advise an Order Updated only where it corrects the Order ([#4256](https://github.com/getsphericon/sphericon/issues/4256)) ([18dc416](https://github.com/getsphericon/sphericon/commit/18dc416f1758eb5974152dc60329412c59c382bb))
* **preferences:** promise messages about the account and orders only on an email page ([#4253](https://github.com/getsphericon/sphericon/issues/4253)) ([8de9a31](https://github.com/getsphericon/sphericon/commit/8de9a31646a88d810e4bd1f4e2638be2af144f61))
* **providers:** keep why the provider catalog is unavailable ([#4328](https://github.com/getsphericon/sphericon/issues/4328)) ([a12311d](https://github.com/getsphericon/sphericon/commit/a12311d076679aa43e45ac60d243fbbb35482269))
* **sending:** bring a send that found no place back in less than a second ([#4240](https://github.com/getsphericon/sphericon/issues/4240)) ([864f1ee](https://github.com/getsphericon/sphericon/commit/864f1ee9f4085df22f860272d25c94cbc8647d3d))
* **settings:** show an account's streams and topics in Test connection ([#4270](https://github.com/getsphericon/sphericon/issues/4270)) ([9a1de37](https://github.com/getsphericon/sphericon/commit/9a1de37bafdbe7e0517383f3c7586dc0869e9b36))
* **sources:** wait for the COMMIT of an Event source item whose request ended ([#4257](https://github.com/getsphericon/sphericon/issues/4257)) ([6517deb](https://github.com/getsphericon/sphericon/commit/6517deb9d70811b858909110831329345e33126c)), refs [#4246](https://github.com/getsphericon/sphericon/issues/4246)
* **tracker:** keep track() and identify() over a refresh of the configuration ([#4323](https://github.com/getsphericon/sphericon/issues/4323)) ([7eb7506](https://github.com/getsphericon/sphericon/commit/7eb7506cb0f9dd186cd5c2b2d1fd2d7f63978fab)), refs [#4315](https://github.com/getsphericon/sphericon/issues/4315)
* **webhooks:** leave the URL out of the text of a failed outbound call ([#4255](https://github.com/getsphericon/sphericon/issues/4255)) ([b2fa133](https://github.com/getsphericon/sphericon/commit/b2fa1336bcb2f2b026a1656ee846c05a68cb9103))
* **webhooks:** pause a receiver that answers 429 and leave workers to the others ([#4260](https://github.com/getsphericon/sphericon/issues/4260)) ([5badd16](https://github.com/getsphericon/sphericon/commit/5badd16c53b04821140a5da8d641c02fa0071c49))

## [0.29.1](https://github.com/getsphericon/sphericon/compare/v0.29.0...v0.29.1) (2026-12-29)


### Features

* **api:** let an Organization token invite people, change Roles and Deactivate everywhere ([#4199](https://github.com/getsphericon/sphericon/issues/4199)) ([2d3be12](https://github.com/getsphericon/sphericon/commit/2d3be1282c2e54b77cfe1ca23c278ac81bff955c))
* **api:** run one Backfill batch of a Workspace at a time ([#4211](https://github.com/getsphericon/sphericon/issues/4211)) ([f81cd3f](https://github.com/getsphericon/sphericon/commit/f81cd3f39522559be0f736f9cad575a8616204b0))
* **api:** warn of a backfilled Event without a Contact and name what a repeated order fact differs in ([#4233](https://github.com/getsphericon/sphericon/issues/4233)) ([568c10d](https://github.com/getsphericon/sphericon/commit/568c10d7fca793328d1e61aec5b405948fe0dbc9))
* **compose:** keep the running app until the new release has migrated ([#4216](https://github.com/getsphericon/sphericon/issues/4216)) ([8a4bbd7](https://github.com/getsphericon/sphericon/commit/8a4bbd7fdfc7193415160be2d3e00575f4cc521a))
* **console:** give every table's search one width and make its date filters chips ([#4218](https://github.com/getsphericon/sphericon/issues/4218)) ([ee01e6d](https://github.com/getsphericon/sphericon/commit/ee01e6df55907f7216d15ebd107781370f96a750))
* **console:** make the filters of the audit logs and of recent activity chips ([#4222](https://github.com/getsphericon/sphericon/issues/4222)) ([63a1fb7](https://github.com/getsphericon/sphericon/commit/63a1fb74471fc6895a42a679085d69602ac89c3b))
* **console:** put the color scheme switch back in the header ([#4214](https://github.com/getsphericon/sphericon/issues/4214)) ([947e45a](https://github.com/getsphericon/sphericon/commit/947e45aed427793b550d7d54329136f1a4b5f784))
* **console:** sort the Contacts list and open it with the newest ([#4219](https://github.com/getsphericon/sphericon/issues/4219)) ([ca3a903](https://github.com/getsphericon/sphericon/commit/ca3a90338b9e6dd1c21a489b3ed8272155e7dae1))
* **contacts:** title a contact by its name and set its custom fields apart ([#4226](https://github.com/getsphericon/sphericon/issues/4226)) ([2a6f5e0](https://github.com/getsphericon/sphericon/commit/2a6f5e01f781f4b0091eafbd14076ca3c7e92fa6))
* **mcp:** connect an agent to an Organization that asks before every change ([#4201](https://github.com/getsphericon/sphericon/issues/4201)) ([1d7053f](https://github.com/getsphericon/sphericon/commit/1d7053f76c4cee491a578ef3b1078d386c7bb152))
* **organizations:** delete an Organization with no live Workspace by typing its name ([#4191](https://github.com/getsphericon/sphericon/issues/4191)) ([bf57390](https://github.com/getsphericon/sphericon/commit/bf5739039fded548821786ca46a0fb5facfe92d8)), refs [#4140](https://github.com/getsphericon/sphericon/issues/4140)
* **organizations:** keep the change position of Organizations for a Service feed ([#4224](https://github.com/getsphericon/sphericon/issues/4224)) ([68ca11b](https://github.com/getsphericon/sphericon/commit/68ca11bd160e4d02ddec681c336b55cd98f67fbf))
* **organizations:** read and export the Organization audit log ([#4225](https://github.com/getsphericon/sphericon/issues/4225)) ([ed71979](https://github.com/getsphericon/sphericon/commit/ed7197963d79c3e01fee88475b36bda893ad99d4))
* **preferences:** name the full opt-out by what it stops ([#4208](https://github.com/getsphericon/sphericon/issues/4208)) ([fa411f6](https://github.com/getsphericon/sphericon/commit/fa411f6c233ed5fe3e935ffe012623ddf0acbb8f))
* **webhooks:** say what failed in the connection of a delivery ([#4213](https://github.com/getsphericon/sphericon/issues/4213)) ([3f358bc](https://github.com/getsphericon/sphericon/commit/3f358bc1c5edabb4c30432ab7ddab4f650e660d0))


### Bug Fixes

* **api:** log a report left while it loads as a hang-up, not a server fault ([#4212](https://github.com/getsphericon/sphericon/issues/4212)) ([d0c4dea](https://github.com/getsphericon/sphericon/commit/d0c4dea774c6e60a719c380889fccb98dda191bc))
* **compose:** migrate before the running app is replaced ([#4125](https://github.com/getsphericon/sphericon/issues/4125)) ([ebcc3fb](https://github.com/getsphericon/sphericon/commit/ebcc3fbbb2f3d4304c62bdeeb8d0c73b4ef094af))
* **db:** refuse a release older than the schema's floor ([#4126](https://github.com/getsphericon/sphericon/issues/4126)) ([82bcdf0](https://github.com/getsphericon/sphericon/commit/82bcdf091b2aba1859584d7ff6e3b4432d135cb4))
* **organizations:** lock the same Invitations and Memberships in one order ([#4215](https://github.com/getsphericon/sphericon/issues/4215)) ([003e5b0](https://github.com/getsphericon/sphericon/commit/003e5b08dd3edf6a6a5c26183fc5c1826562ff01))
* **organizations:** name a placed Organization by the Workspace put into it on saas ([dd5b824](https://github.com/getsphericon/sphericon/commit/dd5b82419e8d43a1ce15c0baf4b6eb3c3a269daf))
* **sending:** keep an account its provider refuses out of the log ([#4223](https://github.com/getsphericon/sphericon/issues/4223)) ([7708aeb](https://github.com/getsphericon/sphericon/commit/7708aeb41ca5a74980dbb32aa79d519185757f43))
* settle the Live Events attempt of an Event source delivery that breaks off ([#4230](https://github.com/getsphericon/sphericon/issues/4230)) ([1bc9e12](https://github.com/getsphericon/sphericon/commit/1bc9e12b20718501f9ed9a5118d2436ba2d184ec)), refs [#4176](https://github.com/getsphericon/sphericon/issues/4176)
* **tracking:** list the Instance's own hosts once, none a Tracking domain ([#4209](https://github.com/getsphericon/sphericon/issues/4209)) ([a055029](https://github.com/getsphericon/sphericon/commit/a05502966c6fd78b4161712ff099bcb92a694a47))

## [0.29.0](https://github.com/getsphericon/sphericon/compare/v0.28.0...v0.29.0) (2026-12-28)


### ⚠ BREAKING CHANGES

* **organizations:** the Workspace's account-link-tokens operation, the account_link:open Permission and accountLinkAvailable of a Workspace are gone, and the Account link's token names organization_id and the role in the Organization in place of workspace_id and the Role. Upgrade: if you set an Account link, change the page behind it to read organization_id and role. SPHERICON_INVITATIONS_PER_WORKSPACE_PER_DAY is renamed to SPHERICON_INVITATIONS_PER_ORGANIZATION_PER_DAY, and its limit is shared by all of an Organization's Workspaces. Upgrade: if you set the old variable, set the new one instead.

### Features

* **automations:** preview the Steps after a wait with a sample of its Event ([#4175](https://github.com/getsphericon/sphericon/issues/4175)) ([e0d6047](https://github.com/getsphericon/sphericon/commit/e0d6047b339c0f0c9772117faf7fcaf3b0ed8bfc))
* **organizations:** put an Organization above Workspaces, with its people and its token ([#4146](https://github.com/getsphericon/sphericon/issues/4146)) ([0b3c4b9](https://github.com/getsphericon/sphericon/commit/0b3c4b9381aaa0d9b1a5ecb5b915f5546c4adfbd))
* **sending:** tell a Workspace's Owners when a Connection stops sending ([#4151](https://github.com/getsphericon/sphericon/issues/4151)) ([b7d7200](https://github.com/getsphericon/sphericon/commit/b7d72009a36e860df1e872cced94b8cdd73c7145))
* **sending:** tell the Owners when a provider does not answer an account for hours ([#4187](https://github.com/getsphericon/sphericon/issues/4187)) ([2b35694](https://github.com/getsphericon/sphericon/commit/2b356949795e426f9346ff32e8bbcd3fb9047f75))
* **sources:** say in the Instance's language why an Event source message is refused or ignored ([#4154](https://github.com/getsphericon/sphericon/issues/4154)) ([708ddf1](https://github.com/getsphericon/sphericon/commit/708ddf1ee1a6ae567447fd22c5c9c355fed153b7))
* **usage:** keep the number a peak metric stands at beside the peak ([#4190](https://github.com/getsphericon/sphericon/issues/4190)) ([203dbd1](https://github.com/getsphericon/sphericon/commit/203dbd11e6073b326e2927c5d634b115d6689330))


### Bug Fixes

* **api:** say which items of a batch that ran out of time to send again ([#4178](https://github.com/getsphericon/sphericon/issues/4178)) ([4286875](https://github.com/getsphericon/sphericon/commit/4286875017377326cecb9bc6c4280f3a25facea7))
* **api:** show the Audit entries of Ad audiences ([#4181](https://github.com/getsphericon/sphericon/issues/4181)) ([0240836](https://github.com/getsphericon/sphericon/commit/0240836b89c09d5467f3c1deb560962276d58163))
* **automations:** check every Step again at Publish and say where it is refused ([#4173](https://github.com/getsphericon/sphericon/issues/4173)) ([e8b42bf](https://github.com/getsphericon/sphericon/commit/e8b42bf01f7ff3b13933e9770b4569368fadaf90))
* **automations:** end an Enrollment at its goal when the wait's own job handles the open or click first ([#4170](https://github.com/getsphericon/sphericon/issues/4170)) ([999be91](https://github.com/getsphericon/sphericon/commit/999be9197088b6744e39855e87a3ae720ce715e2))
* **broadcasts:** count what is sent before a planned start when judging a limit ([#4174](https://github.com/getsphericon/sphericon/issues/4174)) ([a8612ec](https://github.com/getsphericon/sphericon/commit/a8612ec6ecca3141c9a4e4ac0462a1f63359e3e6))
* **connections:** drop a failed quota read of replaced credentials ([#4169](https://github.com/getsphericon/sphericon/issues/4169)) ([caefabb](https://github.com/getsphericon/sphericon/commit/caefabb92d312e065c9248da9f094f257a7751d4))
* **rules:** refuse a Condition at the test that names what the Workspace lacks ([#4185](https://github.com/getsphericon/sphericon/issues/4185)) ([9fe1885](https://github.com/getsphericon/sphericon/commit/9fe18852602e843704e5f97e89bf17e03b79bf11))
* **segments:** count the members of the version asked for ([#4188](https://github.com/getsphericon/sphericon/issues/4188)) ([c3fb992](https://github.com/getsphericon/sphericon/commit/c3fb992de81d6056c0566ed9f359558c5df63279))
* **sending:** put off a Telegram message that never reached the Bot API ([#4157](https://github.com/getsphericon/sphericon/issues/4157)) ([0ac7ab8](https://github.com/getsphericon/sphericon/commit/0ac7ab8e5f0149824f4ebf2265d6161103b714f9))

## [0.28.0](https://github.com/getsphericon/sphericon/compare/v0.27.0...v0.28.0) (2026-12-28)


### ⚠ BREAKING CHANGES

* **schema:** a release before v0.27.0 does not run on this database schema any more. Upgrade: from a release older than v0.27.0 install v0.27.0 first, which `sphericon upgrade` does by itself.

### Features

* **broadcasts:** judge the limits of a review at the planned start ([#4120](https://github.com/getsphericon/sphericon/issues/4120)) ([5385b02](https://github.com/getsphericon/sphericon/commit/5385b020317409713940a519ac1fb3c7a5d3b1bb))
* **connections:** keep a webhook verified when the service's answer is lost ([#4090](https://github.com/getsphericon/sphericon/issues/4090)) ([e9cdea8](https://github.com/getsphericon/sphericon/commit/e9cdea80536cacdfb7a9f0a3861f164d2fdc940d))
* **console:** put a help menu with the running version in the header ([#4121](https://github.com/getsphericon/sphericon/issues/4121)) ([10587c8](https://github.com/getsphericon/sphericon/commit/10587c807dea1429f3ba3e14cf54ceb997adcc59))
* **results:** compare a Split's paths and the Control group on every Result ([#4122](https://github.com/getsphericon/sphericon/issues/4122)) ([a41d439](https://github.com/getsphericon/sphericon/commit/a41d4398e477be425295d319a756ed33a5df1982))


### Bug Fixes

* **db:** keep one report from taking every database connection ([#4091](https://github.com/getsphericon/sphericon/issues/4091)) ([013f5b0](https://github.com/getsphericon/sphericon/commit/013f5b07d93b519a5f675d7188bf9f0274e7922f))
* **sending:** record the callback address the repair finds set at the Provider ([#4119](https://github.com/getsphericon/sphericon/issues/4119)) ([865c061](https://github.com/getsphericon/sphericon/commit/865c061b37bf1978b7a85a722c183941407b4704))
* **sending:** stop a message whose person opts out while it waits for its slot ([#4098](https://github.com/getsphericon/sphericon/issues/4098)) ([ad777ee](https://github.com/getsphericon/sphericon/commit/ad777eeceab27da1a950f56c2ff17846e3a26b99))
* **sending:** wait out the pause of a provider that does not answer ([#4145](https://github.com/getsphericon/sphericon/issues/4145)) ([9bbf318](https://github.com/getsphericon/sphericon/commit/9bbf3183ed7f77569b813ff085ec870bf5d2b60d))
* **telemetry:** stop OpenTelemetry's own diagnostics from flooding the log ([#4099](https://github.com/getsphericon/sphericon/issues/4099)) ([1b1d292](https://github.com/getsphericon/sphericon/commit/1b1d2928a2a5f4b2d0288d87346dd87bd976f86b))


### Code Refactoring

* **schema:** drop what v0.27.0 stopped using ([#4118](https://github.com/getsphericon/sphericon/issues/4118)) ([fd977de](https://github.com/getsphericon/sphericon/commit/fd977de6319b902cb3d9f5a8cc905d15683cd654))

## [0.27.0](https://github.com/getsphericon/sphericon/compare/v0.26.0...v0.27.0) (2026-12-27)


### ⚠ BREAKING CHANGES

* **api:** the skip reason `unconfirmed` is now `no_confirmation` in `/api`, the `message.skipped` webhook and the console's API. Upgrade: in clients and webhook receivers, replace the skip reason `unconfirmed` with `no_confirmation`; earlier rows read without a reason.
* **identity:** a Sign-up item no longer has a document, and nothing of an existing item but its key, kind, order and mailings mark is carried over. Upgrade: sign-up stops asking the items, the required ones too, until a Staff member writes the line of each in the Staff console, which names them; earlier consents to the operator's mailings no longer count.
* **connections:** the app speaks version 6 of the executor contract, and a connection check, an ad audience and a Sync run have one more reason. Upgrade: update a remote integrations service together with the app; with the embedded adapters there is nothing to do.

### Features

* **api:** skip a send without a needed Confirmation with the reason no_confirmation ([#4077](https://github.com/getsphericon/sphericon/issues/4077)) ([fe1932a](https://github.com/getsphericon/sphericon/commit/fe1932ad56a59a577b3871b4cae92f7ff2b6f19f))
* **automations:** show the WhatsApp message in the Path preview ([#4078](https://github.com/getsphericon/sphericon/issues/4078)) ([8a5d55f](https://github.com/getsphericon/sphericon/commit/8a5d55f8f05bd95be64c88ed33f08f803f33176c))
* **broadcasts:** warn when a Connection's Provider limit per 24 hours will not let a Broadcast out ([#4079](https://github.com/getsphericon/sphericon/issues/4079)) ([8cc62d7](https://github.com/getsphericon/sphericon/commit/8cc62d7e7308bb638ac9e91dad9880dedc31f59c)), refs [#3998](https://github.com/getsphericon/sphericon/issues/3998)
* **connections:** wait as long as a Provider asks and name a request it refused ([#4068](https://github.com/getsphericon/sphericon/issues/4068)) ([b8e5d53](https://github.com/getsphericon/sphericon/commit/b8e5d53de3b36151b3ae820062f46c7f36416359))
* **identity:** a Sign-up item is one line of text with the operator's links ([#4075](https://github.com/getsphericon/sphericon/issues/4075)) ([470fe3a](https://github.com/getsphericon/sphericon/commit/470fe3a645aad4b3b5aeac35ace1493669f0318e))


### Bug Fixes

* **automations:** show a WhatsApp step held for its template as held in the Path preview ([#4070](https://github.com/getsphericon/sphericon/issues/4070)) ([5f8e741](https://github.com/getsphericon/sphericon/commit/5f8e74105009e090982d2f2d38d4291332455ecc))
* **broadcasts:** open the report of a Broadcast made before v0.25.0 ([#4089](https://github.com/getsphericon/sphericon/issues/4089)) ([7809e50](https://github.com/getsphericon/sphericon/commit/7809e5067df52d9af4eeb7eb31e3c8dbf7d65bc3))
* **console:** offer the currencies the server accepts ([#4074](https://github.com/getsphericon/sphericon/issues/4074)) ([23e5372](https://github.com/getsphericon/sphericon/commit/23e53721cc8c5a10d40f50dce8188688cba9e181))
* **identity:** store a long sign-up survey answer written in another alphabet ([#4086](https://github.com/getsphericon/sphericon/issues/4086)) ([2a760ec](https://github.com/getsphericon/sphericon/commit/2a760ec0a2f6d7c52e1442c04a114c56a4617d41))

## [0.26.0](https://github.com/getsphericon/sphericon/compare/v0.25.0...v0.26.0) (2026-12-27)


### ⚠ BREAKING CHANGES

* **schema:** a release before v0.25.0 does not run on this database schema any more. Upgrade: from a release older than v0.25.0 install v0.25.0 first, which `sphericon upgrade` does by itself.

### Bug Fixes

* **sending:** give a message that did not go out back to the maximum per 24 hours ([#4064](https://github.com/getsphericon/sphericon/issues/4064)) ([2c0fd78](https://github.com/getsphericon/sphericon/commit/2c0fd78fd0c8d91541784ff8ac9cec18903df3e1)), refs [#4059](https://github.com/getsphericon/sphericon/issues/4059)


### Code Refactoring

* **schema:** drop the columns v0.25.0 stopped using ([#4063](https://github.com/getsphericon/sphericon/issues/4063)) ([7e993dc](https://github.com/getsphericon/sphericon/commit/7e993dc2274e47024c8174143c389173b8c3636a))

## [0.25.0](https://github.com/getsphericon/sphericon/compare/v0.24.1...v0.25.0) (2026-12-27)


### ⚠ BREAKING CHANGES

* **orders:** revenue amounts of `/api` are decimal strings in the main unit (`"1234.00"`), averages are numbers in the main unit, and the revenue of Orders recorded before this release reads as zero. Upgrade: before upgrading remove the revenue tests of Orders from Segments, Automations and Rules, and write them again afterwards.
* **broadcasts:** a Broadcast's `content` is now `variants`. Upgrade: finish or cancel scheduled and sending Broadcasts before upgrading, and cancel them again before a rollback, then recreate drafts. Reports of Broadcasts made before this release do not open.

### Features

* **broadcasts:** keep a Broadcast's content in its Variants ([#4008](https://github.com/getsphericon/sphericon/issues/4008)) ([3ce681e](https://github.com/getsphericon/sphericon/commit/3ce681e9afab45a551d32a1b99c3c860d3bb1c38))
* **contacts:** show a likely address typo on a CSV import's preview and report ([#4040](https://github.com/getsphericon/sphericon/issues/4040)) ([26ce7b4](https://github.com/getsphericon/sphericon/commit/26ce7b4d7707733276d093fb82b1fef8452d5559))
* **contacts:** warn of a likely address typo on a Contact added in the console ([#4036](https://github.com/getsphericon/sphericon/issues/4036)) ([1430884](https://github.com/getsphericon/sphericon/commit/1430884a7f32d24746fc9eaf651553562783c8bb))
* **contacts:** warn of a likely address typo on the Contact intake, with the suggestion ([#4029](https://github.com/getsphericon/sphericon/issues/4029)) ([dd64870](https://github.com/getsphericon/sphericon/commit/dd64870b089e047aafe30e7f35dc7cbd184ea8e0))
* credit Results to the last click and show them in the reports ([#4025](https://github.com/getsphericon/sphericon/issues/4025)) ([5c7b5e8](https://github.com/getsphericon/sphericon/commit/5c7b5e847ddaeac4fe7c736b00e57da9fc567507))
* **sending:** keep a true maximum per 24 hours and leave a tenth of it to Automations ([#4051](https://github.com/getsphericon/sphericon/issues/4051)) ([a319f84](https://github.com/getsphericon/sphericon/commit/a319f841448ada0fd34f6e45f990dc62913653bf))
* **whatsapp:** add the WhatsApp Channel on the Meta Cloud API ([#4027](https://github.com/getsphericon/sphericon/issues/4027)) ([e188d71](https://github.com/getsphericon/sphericon/commit/e188d71cbf2963e04e6062d9d248bbfd423aa404))
* **whatsapp:** read the phone number behind a number's id ([#4056](https://github.com/getsphericon/sphericon/issues/4056)) ([b289e7f](https://github.com/getsphericon/sphericon/commit/b289e7ff861586a99d132166c87a0fadcbe3ff4d))


### Bug Fixes

* **connections:** settle a deleted connection's unsettled business event deliveries ([#4024](https://github.com/getsphericon/sphericon/issues/4024)) ([4ee2d50](https://github.com/getsphericon/sphericon/commit/4ee2d50701bf24a8ac7956f71f4fe76ca1c9b66d))
* **console:** word an account's standing for any Provider ([#4006](https://github.com/getsphericon/sphericon/issues/4006)) ([e6bfb45](https://github.com/getsphericon/sphericon/commit/e6bfb4583a10a717ed8e804bfac8914c113776bc))
* **integrations:** ask the Provider about a sender's hook outside the Workspace lock ([#4022](https://github.com/getsphericon/sphericon/issues/4022)) ([ae67a39](https://github.com/getsphericon/sphericon/commit/ae67a397c3735c4f789c357cd3570a972bbbc6ce))
* **orders:** hold money as an exact decimal in the currency's main unit ([#4044](https://github.com/getsphericon/sphericon/issues/4044)) ([23fbe37](https://github.com/getsphericon/sphericon/commit/23fbe37aafa26eaba7e784cb897f97ac7186d2f8))
* **whatsapp:** keep what a webhook holds beside a part that cannot be read ([#4005](https://github.com/getsphericon/sphericon/issues/4005)) ([3fb1d1e](https://github.com/getsphericon/sphericon/commit/3fb1d1e206a7cc35c7a55993b89187ff57f7a334))

## [0.24.1](https://github.com/getsphericon/sphericon/compare/v0.24.0...v0.24.1) (2026-12-26)


### Features

* **ad-audiences:** add Meta Ads, Google Ads and Telegram Ads, and wait for a list replaced in steps ([#3995](https://github.com/getsphericon/sphericon/issues/3995)) ([c96ace4](https://github.com/getsphericon/sphericon/commit/c96ace4f7a2b9eb85955ff4ebe9ac82662e40c90))
* **ad-audiences:** keep Ad audiences of an account with keys of its own ([#3992](https://github.com/getsphericon/sphericon/issues/3992)) ([03bef36](https://github.com/getsphericon/sphericon/commit/03bef36cdb31babf504a4273a40539bf355402fe))
* **whatsapp:** add a client library of Meta's WhatsApp Cloud API ([#4003](https://github.com/getsphericon/sphericon/issues/4003)) ([440dca6](https://github.com/getsphericon/sphericon/commit/440dca60956dd8beaf4ce2dbe0aff0595f12a0fa))


### Performance Improvements

* drop the indexes no query reads and order the others as their queries do ([#3996](https://github.com/getsphericon/sphericon/issues/3996)) ([1558f02](https://github.com/getsphericon/sphericon/commit/1558f02dfc603b35a73d9b19adce3e494cbd80ba))
* **messages:** index the period the lists of messages filter by ([#3991](https://github.com/getsphericon/sphericon/issues/3991)) ([ba9ee23](https://github.com/getsphericon/sphericon/commit/ba9ee238bb0580c0cc63770701bd265a6f84c0f5))
* read an address's events by one index and leave room for a message's stamps ([#3997](https://github.com/getsphericon/sphericon/issues/3997)) ([61d5632](https://github.com/getsphericon/sphericon/commit/61d5632bba09ba013ee9bf33baaca21f63f3ed91))

## [0.24.0](https://github.com/getsphericon/sphericon/compare/v0.23.1...v0.24.0) (2026-12-26)


### ⚠ BREAKING CHANGES

* this program reads no License key and has no Enterprise feature; no row is deleted. Upgrade: an Instance with a License key stays on its version until it moves to an Enterprise build, and one without a key does nothing; remove analyticsStore from the Helm values.

### Features

* **ad-audiences:** keep a list at an ad platform in step with a segment ([#3989](https://github.com/getsphericon/sphericon/issues/3989)) ([4879fe2](https://github.com/getsphericon/sphericon/commit/4879fe21f08f3b1712a32bc0d55d70d608f7e4aa))
* **api:** a transactional email carries copies, a reply address and files ([#3971](https://github.com/getsphericon/sphericon/issues/3971)) ([caf9d32](https://github.com/getsphericon/sphericon/commit/caf9d32f55a9c9b9e6e2385928988efccea30dad))
* **api:** an Event names its person by any alias key and creates a new Contact ([#3964](https://github.com/getsphericon/sphericon/issues/3964)) ([249a372](https://github.com/getsphericon/sphericon/commit/249a372df892f265bdbe3ef72dd74f5ce715e7ac))
* **api:** list messages and images, upload an image, and filter Contacts and Events ([#3965](https://github.com/getsphericon/sphericon/issues/3965)) ([fb7fae7](https://github.com/getsphericon/sphericon/commit/fb7fae766247d20d8fe77bb21dc36e355432fc40))
* **connections:** connect VK Ads and receive the leads of its forms ([#3982](https://github.com/getsphericon/sphericon/issues/3982)) ([aef4d46](https://github.com/getsphericon/sphericon/commit/aef4d46e651346e171e47275299fd9d36a8a3a6f))
* **connections:** take the new provider adapters ([#3961](https://github.com/getsphericon/sphericon/issues/3961)) ([c756465](https://github.com/getsphericon/sphericon/commit/c7564654e845d16910e6ccd77b98e85c3eb64091))
* **connections:** take what a stream reads after its connection as live ([#3976](https://github.com/getsphericon/sphericon/issues/3976)) ([3ff37a2](https://github.com/getsphericon/sphericon/commit/3ff37a27ebb4476ea4c3809eec463f1859f8206f))
* **console:** list every message of a Workspace, and narrow Contacts and Events by date ([#3985](https://github.com/getsphericon/sphericon/issues/3985)) ([e175eed](https://github.com/getsphericon/sphericon/commit/e175eed90eeee29a1ef7d4842796aa30ac0be642))
* **console:** start the path at the overview and end it at the page ([#3960](https://github.com/getsphericon/sphericon/issues/3960)) ([0159575](https://github.com/getsphericon/sphericon/commit/01595755ebce6baa7e91099414d464bb4f7c0f81))
* **contacts:** change a tag of everything the Contacts list's filters match ([#3974](https://github.com/getsphericon/sphericon/issues/3974)) ([38a07fa](https://github.com/getsphericon/sphericon/commit/38a07fadd01c9bdf8d7ad2fc42c59e8513bdceb8))
* **contacts:** erase the selection of the Contacts list, or everything its filters match ([#3968](https://github.com/getsphericon/sphericon/issues/3968)) ([0604d8b](https://github.com/getsphericon/sphericon/commit/0604d8b5ce089ec41156e069d9a0788d990fe972))
* **contacts:** export the selection of the Contacts list, or everything its filters match ([#3963](https://github.com/getsphericon/sphericon/issues/3963)) ([622e85c](https://github.com/getsphericon/sphericon/commit/622e85c09e3ba7ccba218835d174392234f2acb8))
* **contacts:** select Contacts on a page of the list, and add or remove a Tag ([#3957](https://github.com/getsphericon/sphericon/issues/3957)) ([bd1d61c](https://github.com/getsphericon/sphericon/commit/bd1d61c71c2a420a599ec731558951250d19637f))
* **contacts:** the list shows the Channels a Contact has and filters them with one chip ([#3951](https://github.com/getsphericon/sphericon/issues/3951)) ([bbf6bc9](https://github.com/getsphericon/sphericon/commit/bbf6bc9675fddafe763a4e7593c69d7a2ebdca8b))
* **hooks:** let an email Provider check its webhook address with a GET ([#3959](https://github.com/getsphericon/sphericon/issues/3959)) ([64cb978](https://github.com/getsphericon/sphericon/commit/64cb9780b76c5585e1232a3098966ea57132632c))
* **integrations:** connect accounts that authorize by a client ID and a secret of their own ([#3981](https://github.com/getsphericon/sphericon/issues/3981)) ([63a6756](https://github.com/getsphericon/sphericon/commit/63a6756dc57a08794778068d354da16891ca2128))
* the Enterprise Edition is a module outside this repository ([#3986](https://github.com/getsphericon/sphericon/issues/3986)) ([8332d5b](https://github.com/getsphericon/sphericon/commit/8332d5b2b0bac3926fd100a53fe460cbb3abcc62))


### Bug Fixes

* **api:** refuse an email before a person is asked, and fix what the reviews of the API found ([#3978](https://github.com/getsphericon/sphericon/issues/3978)) ([f875b65](https://github.com/getsphericon/sphericon/commit/f875b657a2bb0d5dd59828540f2f7b8008c5b4a3))
* **broadcasts:** queue a few recipient jobs of each sending account at a time ([#3970](https://github.com/getsphericon/sphericon/issues/3970)) ([33ba84e](https://github.com/getsphericon/sphericon/commit/33ba84e7f03f6f3719149572b90914738244daba))
* **contacts:** refuse a bulk removal of a tag that is still being added ([#3979](https://github.com/getsphericon/sphericon/issues/3979)) ([55aa710](https://github.com/getsphericon/sphericon/commit/55aa71028f01d7ccfad3fdee39f1b8cec6ba9fcb))
* **jobs:** close the connection of the Private Relay download ([#3988](https://github.com/getsphericon/sphericon/issues/3988)) ([8571829](https://github.com/getsphericon/sphericon/commit/857182924a7330dfdf563a56d7a8b442fea6f0d9))
* **sending:** let a send wait in its worker for a free call of its account ([#3945](https://github.com/getsphericon/sphericon/issues/3945)) ([83e2e04](https://github.com/getsphericon/sphericon/commit/83e2e04fb508edf9bf045f0667d07a921af1ce99))

## [0.23.1](https://github.com/getsphericon/sphericon/compare/v0.23.0...v0.23.1) (2026-12-25)


### Features

* **ui:** the Overview shows the last 30 days, and a Summary report any dates ([#3946](https://github.com/getsphericon/sphericon/issues/3946)) ([3263b6d](https://github.com/getsphericon/sphericon/commit/3263b6d3f6b43a9b4275bca415cd370f1bd28af6))


### Bug Fixes

* **webhooks:** speak HTTP/2 to a receiver that agreed on it ([#3943](https://github.com/getsphericon/sphericon/issues/3943)) ([4a94a80](https://github.com/getsphericon/sphericon/commit/4a94a80e16ed48c71ee8eea0b88176360f31a3ac)), refs [#3941](https://github.com/getsphericon/sphericon/issues/3941)
* **worktrees:** refuse to remove a guarded worktree before anything is deleted ([891e091](https://github.com/getsphericon/sphericon/commit/891e09185de0d0fb5576eeb196c3deeedc1a5a0a))


### Performance Improvements

* read once what a loop read for every row ([#3942](https://github.com/getsphericon/sphericon/issues/3942)) ([69da40e](https://github.com/getsphericon/sphericon/commit/69da40e74dabf256b68e58c514173f4ff80d933b))

## [0.23.0](https://github.com/getsphericon/sphericon/compare/v0.22.0...v0.23.0) (2026-12-25)


### ⚠ BREAKING CHANGES

* **config:** SPHERICON_CORS_ORIGINS and the variables of those bounds are removed, and two variables are renamed; the start names the ones still set. Upgrade: rename SPHERICON_PROVIDER_OAUTH_SECRETS to SPHERICON_PROVIDER_OAUTH_APPS and SPHERICON_RIVER_DB_MAX_CONNS to SPHERICON_DB_QUEUE_MAX_CONNS, and remove analyticsStore.lag from the Helm values.

### Features

* **config:** a variable only for what an operator knows better than the product ([#3935](https://github.com/getsphericon/sphericon/issues/3935)) ([2ec8290](https://github.com/getsphericon/sphericon/commit/2ec82906b98f64585e871396bc5077907a65ca1d))
* **segments:** open a segment on its overview and count its condition as it is edited ([#3933](https://github.com/getsphericon/sphericon/issues/3933)) ([3a247f1](https://github.com/getsphericon/sphericon/commit/3a247f1f1b8eed2e177a61a1d53f46eb29719182))
* **segments:** show each segment's size and uses in the list and sort it ([#3936](https://github.com/getsphericon/sphericon/issues/3936)) ([3c7898e](https://github.com/getsphericon/sphericon/commit/3c7898eda06c244943fb01a5f6ac903398e0449d))


### Bug Fixes

* **console:** read a Workspace in its deletion window instead of answering 500 ([#3934](https://github.com/getsphericon/sphericon/issues/3934)) ([fc9b0cd](https://github.com/getsphericon/sphericon/commit/fc9b0cded9fc126f047f0647d7761cf5b3995ac1)), refs [#3931](https://github.com/getsphericon/sphericon/issues/3931)

## [0.22.0](https://github.com/getsphericon/sphericon/compare/v0.21.0...v0.22.0) (2026-12-25)


### ⚠ BREAKING CHANGES

* **api:** /site is now /ui and /staff is /ui-staff. Upgrade: give a sign-in provider the URI /ui/sign-in-providers/{provider}/callback.
* **sdks:** packages/node is gone. Upgrade: nothing to do on the instance; code that uses @sphericon/node installs github:getsphericon/sphericon-sdk-node.
* **sdks:** the Go module is github.com/getsphericon/sphericon-sdk-go, the Java package com.getsphericon:sphericon-sdk, and the others are installed from their repositories. Upgrade: nothing to do on the instance; code that uses one of these SDKs installs it from its new repository.

### Features

* **console:** keep the sidebar always shown on a wide screen ([f62873d](https://github.com/getsphericon/sphericon/commit/f62873d518e1fbfbe3f270c1a0540817d0094156))
* **email:** add a merge tag that writes the Postal address on one line ([#3917](https://github.com/getsphericon/sphericon/issues/3917)) ([50e746c](https://github.com/getsphericon/sphericon/commit/50e746ce45c9607316b27bbc085a3986a36dd779)), refs [#3813](https://github.com/getsphericon/sphericon/issues/3813)
* **email:** give a variable a fallback and keep Liquid out of an email's text ([#3929](https://github.com/getsphericon/sphericon/issues/3929)) ([468e95f](https://github.com/getsphericon/sphericon/commit/468e95fe2d43512c383cf72a8440a223b0391bab))
* **i18n:** show the interface in Russian and Spanish, chosen by SPHERICON_APP_LOCALE ([#3920](https://github.com/getsphericon/sphericon/issues/3920)) ([2749170](https://github.com/getsphericon/sphericon/commit/2749170979fce549faf2541ae65b96684d3fb1b8))
* let a workspace write its confirmation email's button label and closing line ([#3919](https://github.com/getsphericon/sphericon/issues/3919)) ([952124a](https://github.com/getsphericon/sphericon/commit/952124a549fabbd1417bb77960f933c7d0a1f3ca)), refs [#3886](https://github.com/getsphericon/sphericon/issues/3886)
* **sdks:** the Node client moves to a repository of its own ([#3924](https://github.com/getsphericon/sphericon/issues/3924)) ([e7a7594](https://github.com/getsphericon/sphericon/commit/e7a75944411a48e25206f2a4b89da89c3340cbf0))
* **sdks:** the server SDKs move to repositories of their own ([#3910](https://github.com/getsphericon/sphericon/issues/3910)) ([1a81de6](https://github.com/getsphericon/sphericon/commit/1a81de6a15ce8182df71be175595d2d3a0b5d8de))
* **sending:** write the sender setup test in the Workspace's Brand kit ([#3916](https://github.com/getsphericon/sphericon/issues/3916)) ([a54da2a](https://github.com/getsphericon/sphericon/commit/a54da2a2aa780b3a609322f127fc403099bd9482))


### Bug Fixes

* **brand-kit:** refuse a footer whose Liquid cannot be rendered ([#3922](https://github.com/getsphericon/sphericon/issues/3922)) ([f897363](https://github.com/getsphericon/sphericon/commit/f89736309415b824bd0bcd6f2df9a6fbe82e438a))
* **ci:** bring the nightly's links, timing and provider share test back to green ([#3927](https://github.com/getsphericon/sphericon/issues/3927)) ([7d182cb](https://github.com/getsphericon/sphericon/commit/7d182cbf90aad88c3b98e3258efefc0fe555b27f))
* **connections:** give a Data source its receiving address when it is connected ([#3915](https://github.com/getsphericon/sphericon/issues/3915)) ([6cf4053](https://github.com/getsphericon/sphericon/commit/6cf405315ab2ecae0638e2eb2acca43c61f45696))
* **i18n:** word the app's own texts in the Instance's language on the console ([#3930](https://github.com/getsphericon/sphericon/issues/3930)) ([13e5d02](https://github.com/getsphericon/sphericon/commit/13e5d021a297c8ec83b196b096e20b6c94ce6f99))
* **liquid:** bound the tags a template leaves open ([#3932](https://github.com/getsphericon/sphericon/issues/3932)) ([1f36118](https://github.com/getsphericon/sphericon/commit/1f361184209b8e996f165eadc2fb3da0ffbd79f5))


### Code Refactoring

* **api:** the consoles' own APIs move to /ui and /ui-staff ([#3926](https://github.com/getsphericon/sphericon/issues/3926)) ([df8ba2e](https://github.com/getsphericon/sphericon/commit/df8ba2e643cdde5472ba4167d155a1b90d0a4501))

## [0.21.0](https://github.com/getsphericon/sphericon/compare/v0.20.2...v0.21.0) (2026-12-25)


### ⚠ BREAKING CHANGES

* **sdks:** the order of the SDKs' connect arguments changed, and Go's NewClient takes the generated client's options through WithClientOptions.
* **identity:** minting a Personal token and approving an Agent connection are refused without the proof of identity. Upgrade: send currentPassword with both /site requests, or make them on a session with a fresh provider sign-in or Passkey check.
* **api:** listing and reading Enrollments and their timeline needs enrollments:read and contacts:read. Upgrade: give the API tokens that read Enrollments both scopes.
* **api:** the X-Request-ID response header is the server's own id, not the one the request sent. Upgrade: read the id from the response; the client's own value is client_request_id in the access log.
* **sending:** a read of an Integration leaves out the values its Provider's schema marks writeOnly. Upgrade: save each sender that holds such a value once, so that it is no longer read back.
* **identity:** a client's metadata document on an internal host is no longer fetched. Upgrade: connect such a client by dynamic registration, which fetches nothing.
* **api:** PATCH of a Connection over /api and MCP requires the ETag of a read in If-Match, and the Audit action connection.authorization_update is replaced by connection.update. Upgrade: none

### Features

* **analytics:** read the console's reports over any dates ([#3868](https://github.com/getsphericon/sphericon/issues/3868)) ([00b81d5](https://github.com/getsphericon/sphericon/commit/00b81d582196cd548675a2d955ea9c45cfc5ab33))
* **api:** name a Connection's revision on its edits and audit them ([#3872](https://github.com/getsphericon/sphericon/issues/3872)) ([2c6a590](https://github.com/getsphericon/sphericon/commit/2c6a5903a621a9b7288cd543609669bf1c864fa1))
* **compose:** start with no settings, and attach the file to each release ([#3867](https://github.com/getsphericon/sphericon/issues/3867)) ([1572582](https://github.com/getsphericon/sphericon/commit/1572582998cc3c504edb7c53c0a73d6b8e01d5fb))
* **config:** let a new Instance make its own encryption key and JWT secret ([#3865](https://github.com/getsphericon/sphericon/issues/3865)) ([8a577cb](https://github.com/getsphericon/sphericon/commit/8a577cbce302d899fd79931ad4ff0d911e5853ad))
* **config:** start an Instance from one data directory and a database ([#3869](https://github.com/getsphericon/sphericon/issues/3869)) ([258bfb5](https://github.com/getsphericon/sphericon/commit/258bfb525ba8d7a7cff0b59eebe0c6fc6f140ff3))
* **identity:** ask for proof of identity before a personal token or an agent connection, and mail the owner ([#3890](https://github.com/getsphericon/sphericon/issues/3890)) ([e1b4331](https://github.com/getsphericon/sphericon/commit/e1b4331400d683fd5fb60a9828a1b2930e2835a9))
* **mcp:** tell tool calls apart in traces and metrics ([#3891](https://github.com/getsphericon/sphericon/issues/3891)) ([6939e2d](https://github.com/getsphericon/sphericon/commit/6939e2d169aa9cd2e44f9f13d6b9a6565fed3af1))
* **orders:** record a store's refunds, cancellations and edits of an order once ([#3906](https://github.com/getsphericon/sphericon/issues/3906)) ([7eea7cd](https://github.com/getsphericon/sphericon/commit/7eea7cdfe916f85b4db098cc59218eab220b4808))
* **providers:** accept every Provider's signed callbacks over the new adapter contract ([#3896](https://github.com/getsphericon/sphericon/issues/3896)) ([5dd6bfb](https://github.com/getsphericon/sphericon/commit/5dd6bfbf3cb6605f9fa8776b224e5b7cfe8b865e))
* **providers:** count the records an import cannot read and keep a large callback part by part ([#3912](https://github.com/getsphericon/sphericon/issues/3912)) ([9a8e72f](https://github.com/getsphericon/sphericon/commit/9a8e72ff493fc7567369dde88e083cf180739837))
* **providers:** keep the facts of a Notification reference sealed and erase them with its person ([#3905](https://github.com/getsphericon/sphericon/issues/3905)) ([817a528](https://github.com/getsphericon/sphericon/commit/817a5287cf60825dfbe92027449dce062ba1be87))
* **providers:** keep the secret a topic subscription made and apply subscriptions again ([#3904](https://github.com/getsphericon/sphericon/issues/3904)) ([3ffe1a8](https://github.com/getsphericon/sphericon/commit/3ffe1a8e85d0b66e845b8921299ee6d96820e149))
* **release:** attach a .deb and an .rpm with the systemd service ([#3873](https://github.com/getsphericon/sphericon/issues/3873)) ([9d596ff](https://github.com/getsphericon/sphericon/commit/9d596ffd5a610a3ea85a84ec0fa6ff63bafca026))
* **sdks:** connect with a token alone and name the API's own address in the console ([#3907](https://github.com/getsphericon/sphericon/issues/3907)) ([03bd0b4](https://github.com/getsphericon/sphericon/commit/03bd0b487a9e732dbf65aa9e4c8d2c3d6310cd41)), refs [#3899](https://github.com/getsphericon/sphericon/issues/3899)
* **server:** name a request's span and metrics by its route ([#3888](https://github.com/getsphericon/sphericon/issues/3888)) ([d518577](https://github.com/getsphericon/sphericon/commit/d518577a07997f3814fc845ab5703c862ebe8415))
* word the recipient pages, form phrases and refusals in the browser's language ([#3897](https://github.com/getsphericon/sphericon/issues/3897)) ([cf812ab](https://github.com/getsphericon/sphericon/commit/cf812ab7b7f5b722f04f1cfe69fab32be19efa65))


### Bug Fixes

* **api:** list every host a message reaches, and keep an HTTP call's secrets to their destination ([#3857](https://github.com/getsphericon/sphericon/issues/3857)) ([174a29b](https://github.com/getsphericon/sphericon/commit/174a29bd312adf6eed124ed09c9de68c820c85c1))
* **api:** read an Enrollment only with the right to read Contacts ([#3880](https://github.com/getsphericon/sphericon/issues/3880)) ([9286a75](https://github.com/getsphericon/sphericon/commit/9286a751e1d3390c0a486251f5cd3f468edcce54))
* **auth:** show a refused passkey sign-in chosen from autofill ([#3876](https://github.com/getsphericon/sphericon/issues/3876)) ([f9434a9](https://github.com/getsphericon/sphericon/commit/f9434a95aac43760ef2193ccebf46c7f1eb6a343))
* bound the date filter and idle outbound connections, and mark an attempt's event type untrusted ([#3883](https://github.com/getsphericon/sphericon/issues/3883)) ([fb32569](https://github.com/getsphericon/sphericon/commit/fb32569937d4296adbb37a820e2f54c0e7b8cc30))
* bring the checks on main back to green ([#3881](https://github.com/getsphericon/sphericon/issues/3881)) ([c62210a](https://github.com/getsphericon/sphericon/commit/c62210a309927c573115ff33368ed80cf86131df))
* **charts:** read the API operation from the label the metrics carry ([#3879](https://github.com/getsphericon/sphericon/issues/3879)) ([aa1193d](https://github.com/getsphericon/sphericon/commit/aa1193df18a30c8b04adda28295af243a7fae676))
* **connections:** verify an OAuth callback before answering anything about its account ([#3900](https://github.com/getsphericon/sphericon/issues/3900)) ([fb76225](https://github.com/getsphericon/sphericon/commit/fb7622588411d0f5992641f2071a030f13a28c17))
* **consent:** count consent given through a Captured message only for Test inbox sends ([#3892](https://github.com/getsphericon/sphericon/issues/3892)) ([0740316](https://github.com/getsphericon/sphericon/commit/07403165c7d92912090ed22a123f4eb019b60007))
* **console:** keep the saved draft of an on-site form in its editor ([#3871](https://github.com/getsphericon/sphericon/issues/3871)) ([5b6a552](https://github.com/getsphericon/sphericon/commit/5b6a552b1f7022f12233c0e4a4d699b3b46d5226))
* **console:** say that Revoke all revokes your own tokens and connections ([#3898](https://github.com/getsphericon/sphericon/issues/3898)) ([36ca403](https://github.com/getsphericon/sphericon/commit/36ca40373632b2e71d7572b61df924c7520967da))
* count a footer tag as used only where a render reads it ([#3894](https://github.com/getsphericon/sphericon/issues/3894)) ([7c9120d](https://github.com/getsphericon/sphericon/commit/7c9120daa07a58d31b3506432575cad85e86556f)), refs [#3885](https://github.com/getsphericon/sphericon/issues/3885)
* **identity:** ask the sign-up items when a sign-up is completed from another browser ([#3875](https://github.com/getsphericon/sphericon/issues/3875)) ([a2db69f](https://github.com/getsphericon/sphericon/commit/a2db69f1f99479a0e5aec463008cd38d45680397))
* **identity:** complete a sign-up, an acceptance and a link on what is stored when they land ([#3851](https://github.com/getsphericon/sphericon/issues/3851)) ([4798b3f](https://github.com/getsphericon/sphericon/commit/4798b3f3d2a5df8fc88a6683364d63e95a04e327))
* **identity:** confirm a GitHub address by mail before it links or joins ([#3870](https://github.com/getsphericon/sphericon/issues/3870)) ([ab3219b](https://github.com/getsphericon/sphericon/commit/ab3219b01f9f0a6cd609e75b0903789c9b517662))
* **identity:** read a member's, a Staff member's and a session's right again where it is used ([#3856](https://github.com/getsphericon/sphericon/issues/3856)) ([b8c85da](https://github.com/getsphericon/sphericon/commit/b8c85dad77841f72392767132260751ffb40d847))
* **identity:** recheck every domain in turn, and end what a changed session or Role no longer allows ([#3889](https://github.com/getsphericon/sphericon/issues/3889)) ([fbfd697](https://github.com/getsphericon/sphericon/commit/fbfd69744c58d092a8082b74d788a92c0fbc94f0))
* **lint:** bring main back to green ([#3911](https://github.com/getsphericon/sphericon/issues/3911)) ([9063c91](https://github.com/getsphericon/sphericon/commit/9063c91af2d877914ca2365c31b9d6b92b66c1e5))
* **lint:** weigh a cached template without an unchecked conversion ([#3895](https://github.com/getsphericon/sphericon/issues/3895)) ([22f677b](https://github.com/getsphericon/sphericon/commit/22f677bb875bce8f1fc625572348869b3294f928))
* **logging:** write the logs to stdout ([#3877](https://github.com/getsphericon/sphericon/issues/3877)) ([ef2badf](https://github.com/getsphericon/sphericon/commit/ef2badfd2b4e3569d15aedd1ce477eb2419847db))
* **mcp:** time a request by the Instance's clock ([#3901](https://github.com/getsphericon/sphericon/issues/3901)) ([0f435aa](https://github.com/getsphericon/sphericon/commit/0f435aadbaa19eb67387fc4e13796f1f5d1e12ab))
* **providerguard:** read "resend" as the English word outside a Provider's context ([#3902](https://github.com/getsphericon/sphericon/issues/3902)) ([c4b677c](https://github.com/getsphericon/sphericon/commit/c4b677c2473388bab6d021661c0028a1733881ff))
* **providers:** bring the fixtures and the analytics store's module to the new adapter contract ([#3903](https://github.com/getsphericon/sphericon/issues/3903)) ([9c541e2](https://github.com/getsphericon/sphericon/commit/9c541e2aee090d0c2946a76424c3a9a08242cd3a))
* report delivery callbacks on the sender, not as unavailable on the account ([#3909](https://github.com/getsphericon/sphericon/issues/3909)) ([7dd2a74](https://github.com/getsphericon/sphericon/commit/7dd2a74dcba5f4ff4ebfc41278e2e1040c19a74a))
* **sending:** never read back a sender secret, and check a send, an erasure and a form where they act ([#3858](https://github.com/getsphericon/sphericon/issues/3858)) ([c9c7ce3](https://github.com/getsphericon/sphericon/commit/c9c7ce383420980a190233e19204c880fe2ad177))

## [0.20.2](https://github.com/getsphericon/sphericon/compare/v0.20.1...v0.20.2) (2026-12-24)


### Features

* **api:** read the Event log and what an Event's properties hold ([#3845](https://github.com/getsphericon/sphericon/issues/3845)) ([6e203ff](https://github.com/getsphericon/sphericon/commit/6e203ffaa12f3b2145b672abbed25ab70ddfbc62))
* **console:** ask before a modal form drops unsaved edits ([#3846](https://github.com/getsphericon/sphericon/issues/3846)) ([6b822c2](https://github.com/getsphericon/sphericon/commit/6b822c28b49fa982062e703e47a71744b8e0d288))
* **console:** name the record in the remaining confirmations ([#3862](https://github.com/getsphericon/sphericon/issues/3862)) ([5d8c57a](https://github.com/getsphericon/sphericon/commit/5d8c57a27b3ca9bfa84e0251d0d151b5a2629bf3))
* **contacts:** pick the file of a CSV import in a dialog over the list ([#3855](https://github.com/getsphericon/sphericon/issues/3855)) ([00f5b08](https://github.com/getsphericon/sphericon/commit/00f5b084a1f157822ca7d6f4eb5b3a0a29fd13b9))
* erase a person by phone number ([#3861](https://github.com/getsphericon/sphericon/issues/3861)) ([1d9c6d3](https://github.com/getsphericon/sphericon/commit/1d9c6d3001471c4771e463becafc54c987382378))
* **identity:** ask who recommended the product in the Sign-up survey ([#3859](https://github.com/getsphericon/sphericon/issues/3859)) ([c35aad4](https://github.com/getsphericon/sphericon/commit/c35aad49b690625b16f6ff8c95191970179ab0dd))
* refuse to start with an encryption key that is not the database's ([#3863](https://github.com/getsphericon/sphericon/issues/3863)) ([4e5253d](https://github.com/getsphericon/sphericon/commit/4e5253db6bd755d8665cf9e9152e773b70cafad6))
* **ui:** chart rules, lines for independent figures, a name for every chart ([#3854](https://github.com/getsphericon/sphericon/issues/3854)) ([a84a1b6](https://github.com/getsphericon/sphericon/commit/a84a1b6c4784a00d1c8a37e8bbe376f694248626))
* **ui:** name the time zone where an exact time is acted on ([#3850](https://github.com/getsphericon/sphericon/issues/3850)) ([a807dd7](https://github.com/getsphericon/sphericon/commit/a807dd7e941b82aa72a1d9192c791783e01848b6))


### Bug Fixes

* **api:** spend the bootstrap token on the first API token it mints ([#3847](https://github.com/getsphericon/sphericon/issues/3847)) ([2f2ab20](https://github.com/getsphericon/sphericon/commit/2f2ab20eb2f1e83a131c75c3da65716be46726a1))
* **events:** list the Event log newest first by id and index that order ([#3853](https://github.com/getsphericon/sphericon/issues/3853)) ([a4d49b5](https://github.com/getsphericon/sphericon/commit/a4d49b5be265e39ef9cdc487793db2793e4f316d))
* **identity:** accept no invitation and join by no link before the second step ([#3852](https://github.com/getsphericon/sphericon/issues/3852)) ([265af11](https://github.com/getsphericon/sphericon/commit/265af11c9857779b6eedd998f092ae636ecc703a))
* **liquid:** bound a capture, a range, a filter chain and a tag while they are read ([#3803](https://github.com/getsphericon/sphericon/issues/3803)) ([fde315d](https://github.com/getsphericon/sphericon/commit/fde315dd1d6dbc9b7b42c878077921477d1876da))
* **sending:** hold a request from a message's signed link to the Workspace's confirmation cap alone ([#3849](https://github.com/getsphericon/sphericon/issues/3849)) ([c0549ae](https://github.com/getsphericon/sphericon/commit/c0549ae01c8176ac93b139af38d301d455df4a82))

## [0.20.1](https://github.com/getsphericon/sphericon/compare/v0.20.0...v0.20.1) (2026-12-24)


### Bug Fixes

* **auth:** let a Passkey login through the Login throttle's delay ([#3818](https://github.com/getsphericon/sphericon/issues/3818)) ([71156c9](https://github.com/getsphericon/sphericon/commit/71156c92f4123796a1b3c15b46af6b7b82c76927))
* publish the compose file's port on loopback only ([#3816](https://github.com/getsphericon/sphericon/issues/3816)) ([1b2ca0e](https://github.com/getsphericon/sphericon/commit/1b2ca0e4762a463fe831e3e8849fed3beb06a896))
* **sending:** read a Provider that tells no send quota or MAIL FROM records ([#3820](https://github.com/getsphericon/sphericon/issues/3820)) ([6f41ac3](https://github.com/getsphericon/sphericon/commit/6f41ac315aecdb302e4fc93874a4f70ced83834d))

## [0.20.0](https://github.com/getsphericon/sphericon/compare/v0.19.0...v0.20.0) (2026-12-24)


### ⚠ BREAKING CHANGES

* **api:** GET /api/automations/{automationId}/report takes from and to, the first and last day of the report, in place of period, and its answer has no period; without them it is the last 30 days. Upgrade: none
* **auth:** POST /api/segments/preview and an Automation's path-preview need contacts:read, a Webhook endpoint that selects audit.entry needs audit:read, and a token that expires mints only tokens that expire no later. Upgrade: give the API tokens that call these operations the added scope.
* **mcp:** over /mcp a send asks the person at the client each time; the new scope mcp:persistent_approval covers messages to one address. Upgrade: put mcp:persistent_approval on an API token that sends single emails over /mcp with no person at hand, and the read scope of what it sends.

### Features

* **api:** a Contact's messages are listed, with why one was not sent ([#3801](https://github.com/getsphericon/sphericon/issues/3801)) ([b9f6e33](https://github.com/getsphericon/sphericon/commit/b9f6e336663612d20b1792b77908d529ea82c4d3))
* **api:** read the results of the whole Workspace in one overview ([#3812](https://github.com/getsphericon/sphericon/issues/3812)) ([aef37d5](https://github.com/getsphericon/sphericon/commit/aef37d55b6c1d8cc85c6aa5e02bce49cd882c793))
* **mcp:** a person approves what an agent sends ([#3798](https://github.com/getsphericon/sphericon/issues/3798)) ([586fd49](https://github.com/getsphericon/sphericon/commit/586fd49b35c11db1a6359263b4a72810da3b6af7))
* **mcp:** every tool has a title ([#3800](https://github.com/getsphericon/sphericon/issues/3800)) ([5824206](https://github.com/getsphericon/sphericon/commit/582420610d8eb8326f5fa1dd647342a31a773677))


### Bug Fixes

* **auth:** ask for the scope, the proof and the limit an operation needs ([#3789](https://github.com/getsphericon/sphericon/issues/3789)) ([0f48a5a](https://github.com/getsphericon/sphericon/commit/0f48a5a5b5d271c7a75da70562f988dfb9ab38ee))
* **ci:** check everything since the last successful run on a push to main ([#3815](https://github.com/getsphericon/sphericon/issues/3815)) ([a552977](https://github.com/getsphericon/sphericon/commit/a552977750197073ab3f5f4d38867ff5ed307b1d))
* **console:** keep the focus when an import's value or an Automation's event is removed ([#3794](https://github.com/getsphericon/sphericon/issues/3794)) ([d275b34](https://github.com/getsphericon/sphericon/commit/d275b349452680dfcb4444ecc0d4250865d16ead)), refs [#3748](https://github.com/getsphericon/sphericon/issues/3748)
* **upgrade:** read an Upgrade note that follows the text of its entry ([#3802](https://github.com/getsphericon/sphericon/issues/3802)) ([a7b3e9c](https://github.com/getsphericon/sphericon/commit/a7b3e9cd136e5d465af9f050970c88514f611472))
* **upgrade:** refuse an Upgrade note the changelog would lose, and skip `Upgrade: none` ([#3809](https://github.com/getsphericon/sphericon/issues/3809)) ([c55da16](https://github.com/getsphericon/sphericon/commit/c55da16d0d3f8a0fd60b69c244baabc3320b356e)), refs [#3807](https://github.com/getsphericon/sphericon/issues/3807)

## [0.19.0](https://github.com/getsphericon/sphericon/compare/v0.18.0...v0.19.0) (2026-12-24)


### ⚠ BREAKING CHANGES

* **api:** the four lists no longer answer doc, body, style, live, draft or condition.
* **connections:** the addresses under /hooks/events/ are gone, and a topic subscription of a Connection ends with the upgrade. Upgrade: turn on the live events of each connected store again, and give a service you registered by hand the new address of its Connection.
* **auth:** a token issued over OAuth is refused on /api with 403.
* **forms:** /collect/onsite-form-observations requires sentAt and occurredAt, step is a Form step id instead of an enum, and kind gains reached.
* **analytics:** the Visitor cookie is set on the site's own domain, not on the host.
* **api:** `/api` serves the deliveries at `/business-event-deliveries` instead of `/store-order-deliveries`, with their SDK and MCP operations renamed the same way; the Audit actions `connection.order_event_*` are `connection.business_event_delivery_*`; the table `store_order_events` is `business_event_deliveries`. Upgrade: run `sphericon migrate` (or `sphericon upgrade`) and restart the running processes right after it; update the SDK and call the new paths and operation names.
* **collect:** /collect/events requires sentAt and a clientEventId per event and answers 200 with a result per event, /collect/identify answers 204, and the tracker's queue is _spq.
* **orders:** an order event sent with the collect key, by the tracker or to /collect, records no Order and no revenue.
* **contacts:** hold a Contact's first and last name to 255 characters ([#3736](https://github.com/getsphericon/sphericon/issues/3736))
* **schema:** the database schema moves to Major 8; two unused columns are dropped.
* **connections:** follow a store's subscriptions and skip a record the app refuses ([#3635](https://github.com/getsphericon/sphericon/issues/3635))
* **deps:** a Form's challenge and proof have the ALTCHA v2 shape. Upgrade: nothing to do; for up to an hour after the update a browser with a cached display.js or solver.js cannot submit a Form.
* **forms:** an On-site form with several triggers shows on the first that fires, not once all have; the pages seen in the visit are a condition. Upgrade: review the On-site forms that set more than one trigger, and keep only the trigger each should show on.

### Features

* **analytics:** share the Visitor between the subdomains of a site ([72de30e](https://github.com/getsphericon/sphericon/commit/72de30ea42717ad0e6634d605b5d6dba8afc9da6))
* **api:** a list of definitions answers summaries ([#3793](https://github.com/getsphericon/sphericon/issues/3793)) ([83fce69](https://github.com/getsphericon/sphericon/commit/83fce6937a9ccb328cb287f3955b221346a4d815))
* **api:** describe the sections of the reference and name the resource of each operation ([#3767](https://github.com/getsphericon/sphericon/issues/3767)) ([bf4295e](https://github.com/getsphericon/sphericon/commit/bf4295ea2b9c8e31a5d32dde7b65b173430c67b8))
* **api:** find a contact by its email, phone or subject id ([#3790](https://github.com/getsphericon/sphericon/issues/3790)) ([d603ab9](https://github.com/getsphericon/sphericon/commit/d603ab92df79f51e7b89a8f4b4516d2fda815536))
* **auth:** an Agent connection's token works at /mcp only ([#3781](https://github.com/getsphericon/sphericon/issues/3781)) ([a2e0f78](https://github.com/getsphericon/sphericon/commit/a2e0f7825f290fefe0382ea8eb6a9f9ff2a10b24))
* **auth:** keep the password when the link is opened where the User signed in ([#3777](https://github.com/getsphericon/sphericon/issues/3777)) ([d077ec8](https://github.com/getsphericon/sphericon/commit/d077ec8001679d8c29bd123f158c87615d3d08a3))
* **broadcasts:** unschedule a scheduled Broadcast from the console ([#3606](https://github.com/getsphericon/sphericon/issues/3606)) ([ada1935](https://github.com/getsphericon/sphericon/commit/ada193580eef311cf53761ae27d698983427b127))
* **collect:** answer each event of a batch and read its time as an age ([6cd4a8b](https://github.com/getsphericon/sphericon/commit/6cd4a8b0f2fdb7da818251792101597b40ee93b2))
* **config:** give links and inbound addresses origins of their own ([#3788](https://github.com/getsphericon/sphericon/issues/3788)) ([c3a3b2c](https://github.com/getsphericon/sphericon/commit/c3a3b2cb9d76236b1b0737c1f3024d75a01d5172))
* **connections:** a Connection's hook address is its key alone ([#3782](https://github.com/getsphericon/sphericon/issues/3782)) ([1e480bf](https://github.com/getsphericon/sphericon/commit/1e480bfe802f236cb414a4f1a8601c1a75753b76))
* **connections:** connect HubSpot, Pipedrive and Salesforce ([#3792](https://github.com/getsphericon/sphericon/issues/3792)) ([c5a97fd](https://github.com/getsphericon/sphericon/commit/c5a97fddf17a2aadd966fd0546cc50f3331bfe57))
* **connections:** connect Meta Lead Ads ([#3797](https://github.com/getsphericon/sphericon/issues/3797)) ([0b2b11a](https://github.com/getsphericon/sphericon/commit/0b2b11aca9148ebaeaab895aca5e30c402178432))
* **connections:** follow a store's subscriptions and skip a record the app refuses ([#3635](https://github.com/getsphericon/sphericon/issues/3635)) ([5acd4ef](https://github.com/getsphericon/sphericon/commit/5acd4ef0523a396cf1bc045fd693ad7826e74f96))
* **console:** name the record in the confirmations opened from its row or page ([#3739](https://github.com/getsphericon/sphericon/issues/3739)) ([9242939](https://github.com/getsphericon/sphericon/commit/924293998af3fb73f79eed748a385670881ebaf0))
* **console:** name the record in the confirmations opened from its row or page ([#3747](https://github.com/getsphericon/sphericon/issues/3747)) ([9242939](https://github.com/getsphericon/sphericon/commit/924293998af3fb73f79eed748a385670881ebaf0))
* **console:** say what a topic is under the page's name, with a link to its guide ([#3632](https://github.com/getsphericon/sphericon/issues/3632)) ([c06394b](https://github.com/getsphericon/sphericon/commit/c06394b8b058bb643a4b7a0ef3f35d237ff804e1))
* **console:** show every status as an icon and a word instead of a badge ([#3614](https://github.com/getsphericon/sphericon/issues/3614)) ([cb19216](https://github.com/getsphericon/sphericon/commit/cb1921630b3ebf54a1c257ccf0210a6979cce853))
* **console:** show short choices as radio groups and what Save applies as checkboxes ([#3755](https://github.com/getsphericon/sphericon/issues/3755)) ([22e4042](https://github.com/getsphericon/sphericon/commit/22e4042104de600a6e7c1d6844cb8bd55e6ee2c7)), refs [#3741](https://github.com/getsphericon/sphericon/issues/3741)
* **console:** show the path to a page and its status in its header ([#3646](https://github.com/getsphericon/sphericon/issues/3646)) ([5b6d80d](https://github.com/getsphericon/sphericon/commit/5b6d80d4dfdca651cbfcad61b95eec2f62501dd2))
* **console:** the sidebar reads from the Workspace to the person ([#3638](https://github.com/getsphericon/sphericon/issues/3638)) ([5f22124](https://github.com/getsphericon/sphericon/commit/5f221249927f5360761df22a42ac2b66ac3fdc8b))
* **contacts:** bring the contacts of an earlier system as a backfill ([#3763](https://github.com/getsphericon/sphericon/issues/3763)) ([f40d013](https://github.com/getsphericon/sphericon/commit/f40d013316311c6f4be76c8efb2f25ead01163c8))
* **contacts:** hold a Contact's first and last name to 255 characters ([#3736](https://github.com/getsphericon/sphericon/issues/3736)) ([284028c](https://github.com/getsphericon/sphericon/commit/284028c0a14aec8aaab22d5a20e54d310f5ec2fc))
* **forms:** date a form observation by its age, name its step by id and count reached steps ([3cc357e](https://github.com/getsphericon/sphericon/commit/3cc357e2ebb8cc7572b87059fcad21324dc4f853))
* **forms:** show a form on its first trigger and catch bots as spam ([#3599](https://github.com/getsphericon/sphericon/issues/3599)) ([1e59111](https://github.com/getsphericon/sphericon/commit/1e59111b12dc10e657a4873eeed6c42b9b67fe83))
* **mcp:** shrink the tool list a client loads to a quarter ([#3787](https://github.com/getsphericon/sphericon/issues/3787)) ([86c8742](https://github.com/getsphericon/sphericon/commit/86c8742cff452deef8b88e4b78e5bc86682dda4c))
* **orders:** read Orders only from what the shop's server reports ([185520c](https://github.com/getsphericon/sphericon/commit/185520c4468b07bdbb139ec99c697837b4d36a3b))


### Bug Fixes

* **api:** answer a Data export as JSON and review a Broadcast whose account cannot send ([#3616](https://github.com/getsphericon/sphericon/issues/3616)) ([bad7367](https://github.com/getsphericon/sphericon/commit/bad7367a97e2b3ff3aa0f343e4726c97769ea68b)), refs [#3238](https://github.com/getsphericon/sphericon/issues/3238)
* **api:** publish the whole description where a doc comment holds an at sign ([#3760](https://github.com/getsphericon/sphericon/issues/3760)) ([b861ead](https://github.com/getsphericon/sphericon/commit/b861ead3ac8bdc78fb84c75261b11a84605d6f64))
* **auth:** say why verification asks for a password and what to do after it ([#3774](https://github.com/getsphericon/sphericon/issues/3774)) ([891c6e4](https://github.com/getsphericon/sphericon/commit/891c6e49c82dc92943d993fb270fc182cce15f19))
* **auth:** show a refused sign-in in the form, not in a toast ([#3621](https://github.com/getsphericon/sphericon/issues/3621)) ([5ae6477](https://github.com/getsphericon/sphericon/commit/5ae6477df208cc4f637fefd0f4c1788fdeaa8d32))
* **auth:** the sign-up survey shows no error on a question just reached ([#3770](https://github.com/getsphericon/sphericon/issues/3770)) ([6f7cf4a](https://github.com/getsphericon/sphericon/commit/6f7cf4a47528b22c0857abcff99bd06212bbe532))
* **automations:** settle a message whose Enrollment ended before its retry ([#3605](https://github.com/getsphericon/sphericon/issues/3605)) ([38deb00](https://github.com/getsphericon/sphericon/commit/38deb00c506175d2a4265a4f648846d10ffe3ce6))
* **broadcasts:** look for a pending recipient from the end of the send order ([#3708](https://github.com/getsphericon/sphericon/issues/3708)) ([6d42c65](https://github.com/getsphericon/sphericon/commit/6d42c6537799bdbe7ff72982c53abfd0be1237f8))
* **compose:** start without the Analytics store's variables when its profile is off ([#3737](https://github.com/getsphericon/sphericon/issues/3737)) ([9793f5f](https://github.com/getsphericon/sphericon/commit/9793f5fdd5fcc9abeede6a572caa1aeed10e7fd1))
* **connections:** change an OAuth grant with no transaction open ([#3607](https://github.com/getsphericon/sphericon/issues/3607)) ([09d9576](https://github.com/getsphericon/sphericon/commit/09d95768cacac98b3f655124dd8aa27ce2410ed6))
* **connections:** lose no calls to a vanished executor and pause system mail ([#3612](https://github.com/getsphericon/sphericon/issues/3612)) ([3b5f1e0](https://github.com/getsphericon/sphericon/commit/3b5f1e082c9bf142ef5c0f83bceae01bbeb225c4))
* **connections:** name a dropped stream or topic as its manifest last did ([#3613](https://github.com/getsphericon/sphericon/issues/3613)) ([7a8ecb1](https://github.com/getsphericon/sphericon/commit/7a8ecb1f42c86e023d26339b47c0e4aea3bdc589))
* **connections:** stop a store import from hanging and return its last skipped record ([#3639](https://github.com/getsphericon/sphericon/issues/3639)) ([36cc969](https://github.com/getsphericon/sphericon/commit/36cc9690ddbac17abd0823427e2ae19a17c5e2d0))
* **consent:** name the address's current Contact on a one-click unsubscribe ([#3694](https://github.com/getsphericon/sphericon/issues/3694)) ([124b00b](https://github.com/getsphericon/sphericon/commit/124b00b415f065a32fd00314b7d2a53fda8d4658))
* **console:** highlight the Workspace and account menus under the pointer ([#3647](https://github.com/getsphericon/sphericon/issues/3647)) ([86ee256](https://github.com/getsphericon/sphericon/commit/86ee2565fbbb09d12bff3dee696401d7e564c3bd))
* **console:** keep the Contact merge tags out of the enum copies check ([#3719](https://github.com/getsphericon/sphericon/issues/3719)) ([69aeed2](https://github.com/getsphericon/sphericon/commit/69aeed2010a387b2f0b4eff0ba5162690e9444ad))
* **console:** keep the contacts toolbar on one row and its controls one height ([4d7ffcf](https://github.com/getsphericon/sphericon/commit/4d7ffcf4a1e35d63c530905be7837d07ff9005f7))
* **console:** keep the focus and explain the limit in a form's list of rows ([#3749](https://github.com/getsphericon/sphericon/issues/3749)) ([ce703f7](https://github.com/getsphericon/sphericon/commit/ce703f770ca6279c5a2de3a0bf81b43a3689a9c8)), refs [#3740](https://github.com/getsphericon/sphericon/issues/3740)
* **contacts:** an Erasure by address needs nothing to be found and leaves the address nowhere ([#3624](https://github.com/getsphericon/sphericon/issues/3624)) ([c2b17b7](https://github.com/getsphericon/sphericon/commit/c2b17b7e6b1e2d20721dee110f2fc1657a5d3fb0))
* **contacts:** an Erasure takes the person from what identifies and tracks them in a waiting delivery ([#3761](https://github.com/getsphericon/sphericon/issues/3761)) ([48127c1](https://github.com/getsphericon/sphericon/commit/48127c109ac02b6021ed00db1e297dab9c24d1ae))
* **contacts:** give each owner its step of the Erasure of Event copies ([#3634](https://github.com/getsphericon/sphericon/issues/3634)) ([63b074c](https://github.com/getsphericon/sphericon/commit/63b074c4be7370bfdb5230bf23029bf802d67ef1))
* **contacts:** keep another Topic's SMS opt-out when an Erasure finds a hashed one ([#3699](https://github.com/getsphericon/sphericon/issues/3699)) ([ab7c5e5](https://github.com/getsphericon/sphericon/commit/ab7c5e5f330e1cc618d71f74d4aebda2e373ad6d))
* **db:** drop the connection of a cancelled query from the pool ([#3751](https://github.com/getsphericon/sphericon/issues/3751)) ([07cb435](https://github.com/getsphericon/sphericon/commit/07cb435ee1cb724f2e86bf983ae3e33d8760cb85))
* **dev:** show only warnings and errors in the errors pane ([3b239ed](https://github.com/getsphericon/sphericon/commit/3b239ed8be3cbd62ffe7b4bf6e91d6f2a097491d))
* **e2e:** read the Data export by its new response type ([df015a8](https://github.com/getsphericon/sphericon/commit/df015a8068eb134b22630c9deeb898a245a2df04))
* end what a member handed out when they may no longer invite ([#3701](https://github.com/getsphericon/sphericon/issues/3701)) ([a18e099](https://github.com/getsphericon/sphericon/commit/a18e0990a288aa2429016b4f81a5df91655aa247))
* **events:** hold an Event source's request to the request body cap, not to one tracker Event's ([#3762](https://github.com/getsphericon/sphericon/issues/3762)) ([8d93e56](https://github.com/getsphericon/sphericon/commit/8d93e561ac17861368a87997b5a1c37c3d24c3c8))
* **events:** take Segment's batches sent as a bare array, and refuse an old Mailgun callback ([#3773](https://github.com/getsphericon/sphericon/issues/3773)) ([f1a6743](https://github.com/getsphericon/sphericon/commit/f1a674380d40f8d80af2b2633aa48545e02ec0e7))
* **forms:** clear the lint and format findings of the ALTCHA v2 move ([#3617](https://github.com/getsphericon/sphericon/issues/3617)) ([0b40706](https://github.com/getsphericon/sphericon/commit/0b40706d41a078032e83a2ee6223039fbf8e4252))
* **hooks:** a signature that leaves the body out is good for one body ([675ce37](https://github.com/getsphericon/sphericon/commit/675ce37ddb2db6fa1f0e5a845a5102e0ae4e2f46))
* **identity:** put a Workspace back in its feed when an Owner is deactivated or reactivated ([#3643](https://github.com/getsphericon/sphericon/issues/3643)) ([aab2f11](https://github.com/getsphericon/sphericon/commit/aab2f110e66a94fe4b21fbdd6c36c244800343f8))
* **logging:** redact every credential of a request URL in logs and spans ([#3766](https://github.com/getsphericon/sphericon/issues/3766)) ([afa6155](https://github.com/getsphericon/sphericon/commit/afa615521005c15fe74ced9eeead274997ed2e06))
* **mcp:** accept the clients that could not connect, and guard the consent screen ([#3768](https://github.com/getsphericon/sphericon/issues/3768)) ([2145a34](https://github.com/getsphericon/sphericon/commit/2145a348cf1061922e35d229c94b76a1a42d4ec2))
* **sending:** count Telegram text, read HTTP answers, bind /START and release held claims ([#3703](https://github.com/getsphericon/sphericon/issues/3703)) ([f183643](https://github.com/getsphericon/sphericon/commit/f18364353f74a0b5b9eb60996f801eeb16dfc2f4))
* **sending:** settle a message whose Contact was erased before its retry ([#3611](https://github.com/getsphericon/sphericon/issues/3611)) ([3361ae4](https://github.com/getsphericon/sphericon/commit/3361ae44c0156d1e8b579ba1bf1f89f15f23c3c4))
* **sending:** the failure of a message names no one ([#3615](https://github.com/getsphericon/sphericon/issues/3615)) ([4861f80](https://github.com/getsphericon/sphericon/commit/4861f80eb36a44629957168dd11d849a581b3080))
* **server:** a host shared by the tracker and MCP serves /collect too ([#3795](https://github.com/getsphericon/sphericon/issues/3795)) ([abc79f2](https://github.com/getsphericon/sphericon/commit/abc79f2448f35ad6b31953ee6960d204786d2ec5))
* **staff:** name the gated outcome in the Staff login's switch ([09b392a](https://github.com/getsphericon/sphericon/commit/09b392af923e93cdbdd77cd501888a838f3e39aa))
* **tracker:** ask once more for form content that failed to load, then wait for the next configuration ([#3745](https://github.com/getsphericon/sphericon/issues/3745)) ([c1eb403](https://github.com/getsphericon/sphericon/commit/c1eb403dc2df2935c9721f9dcd58b6bcd1e83a24))
* **tracker:** send a stored queue over 64 KiB in several requests, without XState ([#3753](https://github.com/getsphericon/sphericon/issues/3753)) ([b6f30d6](https://github.com/getsphericon/sphericon/commit/b6f30d6bd0d6f753d071356d1925aa4f469426b2))


### Code Refactoring

* **api:** a store order delivery is a Business event delivery ([#3772](https://github.com/getsphericon/sphericon/issues/3772)) ([d77108f](https://github.com/getsphericon/sphericon/commit/d77108f61db09346b1b9fe16c770b28dcdbb10f5))
* **schema:** merge the outbound message unique keys and drop two unread columns ([#3693](https://github.com/getsphericon/sphericon/issues/3693)) ([c9d2a87](https://github.com/getsphericon/sphericon/commit/c9d2a872425372f991fa811b151ecde8a5fa8770))


### Build System

* **deps:** update the dependencies and move the Form proof of work to ALTCHA v2 ([#3608](https://github.com/getsphericon/sphericon/issues/3608)) ([17d2fb3](https://github.com/getsphericon/sphericon/commit/17d2fb3cdf0378cac09ac4b3d16b2ca4792d6fc3))

## [0.18.0](https://github.com/getsphericon/sphericon/compare/v0.17.0...v0.18.0) (2026-12-22)


### ⚠ BREAKING CHANGES

* **db:** The database schema now starts at Major 7. Upgrade: Back up the previous database and install on a new database. For a disposable development database, run `mise run db:reset`.
* **connections:** the Provider setup values authorizationRequired and settingsIncompatible are gone. Upgrade: nothing to do.
* **api:** `regenerate-secret` is removed from `/api` and `/site`; the console's endpoint menu rotates the secret instead. Upgrade: call `POST /webhooks/{webhookId}/secret-rotations` where you called `regenerate-secret`, and read the new secret from its answer.
* **api:** settle the review of the external API's resource routing ([#3573](https://github.com/getsphericon/sphericon/issues/3573))
* **api:** make Store order deliveries a resource of the external API ([#3563](https://github.com/getsphericon/sphericon/issues/3563))
* the `segment` Automation Trigger, an Automation's `segmentObservation`, an Enrollment's `segmentEntry` and the `segmentEntry` reason of an Enrollment target are removed from the API. Upgrade: the migration drops Segment Triggers; an Automation that started on Segment entry enrolls no one until it gets a new Trigger.
* **api:** finish the external API's resource routing ([#3533](https://github.com/getsphericon/sphericon/issues/3533))
* receive Business events and import independent Data source streams
* External Data sources use ExecutorV3Service, independent import streams and shared topic subscriptions.
* page order event history by cursor and use Orval's generated options throughout ([#3479](https://github.com/getsphericon/sphericon/issues/3479))
* GET /api/.../connections/{connectionId}/order-events takes `cursor` and `limit` instead of `before`, and answers `nextCursor` instead of `nextBefore`.
* use one catalog for all external Providers ([#3446](https://github.com/getsphericon/sphericon/issues/3446))
* the Provider limit moves from each sender to its Connection, a providerLimitSpent attention item is about a Connection, not an Integration, the Connection resource gains sentLast24h on its provider limit, and a store order event gains acknowledgedBy. Upgrade: nothing to run, the migrations apply on start: they add the Connection's limit and standing columns and drop the Integration's, so a limit set on a sender is not carried over and is set again on its Connection.
* every URL follows resource routing ([#3397](https://github.com/getsphericon/sphericon/issues/3397))
* **sending:** createConnection of a sending Provider requires its first sender; ConnectionDetails, SiteIntegrationResource and SiteProviderCatalogEntry gain needsAttention, builtIn and sendingChannels (smsSendSchema is gone); the provision-vonage command is provision-account. Upgrade: send the first sender with createConnection; read needsAttention, builtIn and sendingChannels from the API; run provision-account <workspace-id> <provider> <connection-name> --channel sms.
* **sending:** drop the Provider enum and guard Provider ids out of the app ([#3350](https://github.com/getsphericon/sphericon/issues/3350))
* **sending:** put SMS and Telegram on the generic sender with one hook operation ([#3348](https://github.com/getsphericon/sphericon/issues/3348))
* **team:** the /site invite operation takes a list of addresses, and removing a member deactivates them. Upgrade: none, no production data exists.
* **sending:** sending providers by Provider, built from manifests ([#3332](https://github.com/getsphericon/sphericon/issues/3332))
* **segments:** keep Segment versions and pin one in every use ([#3303](https://github.com/getsphericon/sphericon/issues/3303))
* **settings:** manage data source connections by service ([#3301](https://github.com/getsphericon/sphericon/issues/3301))
* **events:** queued jobs and journal entries under a retired event name no longer decode.
* **connections:** POST /connections rejects a body without providerId. Upgrade: send providerId (for example "vonage") in every Connection create request.
* **sending:** the provider executor contract makes the callback result a oneof. Upgrade: run a remote provider executor of the integrations release this version pins, updated together with the app.
* SitePreferenceTrackingGrant is renamed SitePreferenceGrant and types the preference page's widening; SitePreferenceWidening no longer has fresh_link.
* EnrollmentTimelineStep.reason is replaced by skipReason, failure and httpFailure, and its outcome no longer carries the message's state, which moves to messageState; PathPreviewSend.reason is replaced by skippedReason, holdReason, deferralCause and renderError; entryVerdict is enrolled or skipped, with the reason in skipReason or effectReason; ProviderCatalogEntry.maturity is absent instead of empty.
* Event counts, webhook subscriptions and Automation starts use structural selections. Upgrade: Update integrations to send an action kind and the selected Channels with each Event selection.
* ConnectionCheck.issue and ConnectionFeatureCheck.issue and hookState are absent instead of an empty string, and ProviderCatalogEntry.setup and capabilities, the connection check states, PathPreviewStep.effectReason and the contact.erased identifierKind and requesterKind are closed enums.
* Event source configuration and Keys move to input-specific resources and management routes.
* **settings:** a Mailgun Connection takes a region and a Postmark Connection a message type in place of an SMTP host.
* Event sources require stable message IDs and SDK platform IDs are open strings. Upgrade: Map messageId on track, page, screen and identify. Replace SDK platform and Visitor namespace enum constants with their string IDs.
* The Form host serves the browser SDK and the Tracking domain receives events. Upgrade: Route SPHERICON_FORM_URL to the app or use the app origin by default. Replace the site snippet from Tracking and allow both origins in CSP.
* Sender writes require Connections. SMS over HTTP and generic Ingest are removed. Upgrade: Drain old sends, move routes, configure provider feedback and use Connection IDs in clients.

### Features

* a Connection's Provider limit and standing, settled store order deliveries and team access fixes ([#3392](https://github.com/getsphericon/sphericon/issues/3392)) ([bbb6ba8](https://github.com/getsphericon/sphericon/commit/bbb6ba87bbb683735b291459be3978d39c36ef6c))
* **api:** finish the external API's resource routing ([#3533](https://github.com/getsphericon/sphericon/issues/3533)) ([34134ad](https://github.com/getsphericon/sphericon/commit/34134ad93f52c3ad726304d98b5fa77609d8a6d0))
* **api:** keep Webhook deliveries, redeliver them and rotate the signing secret ([#3576](https://github.com/getsphericon/sphericon/issues/3576)) ([b747d35](https://github.com/getsphericon/sphericon/commit/b747d355bd919e63f6bad2f4ea96a8899fcafca4))
* **api:** make Store order deliveries a resource of the external API ([#3563](https://github.com/getsphericon/sphericon/issues/3563)) ([0fcb4c0](https://github.com/getsphericon/sphericon/commit/0fcb4c0cb29cb6519f122dc0b135b35a3bf85ea9))
* **automations:** show the figures of the Steps that send nothing ([#2962](https://github.com/getsphericon/sphericon/issues/2962)) ([ed606bb](https://github.com/getsphericon/sphericon/commit/ed606bbf08558440561b7963c2fe1937ff5783fa))
* **broadcasts:** pick a new broadcast's channel from a select with none picked ([#3231](https://github.com/getsphericon/sphericon/issues/3231)) ([bd8cc09](https://github.com/getsphericon/sphericon/commit/bd8cc090ccca272d6bb24fdaeec0d91704f5607f))
* **broadcasts:** show the Channel as an icon and list every Channel flat ([#3273](https://github.com/getsphericon/sphericon/issues/3273)) ([f905d3b](https://github.com/getsphericon/sphericon/commit/f905d3b627b2ea8a1c5d890894e9a687bde09dea))
* **checks:** check:copies flags a TypeSpec enum that repeats another ([#3170](https://github.com/getsphericon/sphericon/issues/3170)) ([01f81aa](https://github.com/getsphericon/sphericon/commit/01f81aaf203848f3d947d31294e9f3618f0eadd3))
* configure event reception, subscriptions and import streams independently ([#3478](https://github.com/getsphericon/sphericon/issues/3478)) ([6247dc8](https://github.com/getsphericon/sphericon/commit/6247dc8121eb36b06ef9a08bd126a1f983204490))
* connect CDP Event sources through adapters and retry batches safely ([#2991](https://github.com/getsphericon/sphericon/issues/2991)) ([df789bf](https://github.com/getsphericon/sphericon/commit/df789bf3d6daeee3e7328d3edd8f7050f30c8652))
* **connections:** keep Provider faults apart and run imports in the background ([#3595](https://github.com/getsphericon/sphericon/issues/3595)) ([c2e5b24](https://github.com/getsphericon/sphericon/commit/c2e5b24f1c0ffead63a001af78101769ee935e6a))
* **connections:** require providerId and close the SMS and callback review findings ([#3158](https://github.com/getsphericon/sphericon/issues/3158)) ([7f1c0ba](https://github.com/getsphericon/sphericon/commit/7f1c0ba69675e593d2a1eb92f421028d816485a4))
* **consent:** give the customer's server a Preference page link that only narrows ([#2920](https://github.com/getsphericon/sphericon/issues/2920)) ([aa693a4](https://github.com/getsphericon/sphericon/commit/aa693a4e236b18b0cea3a084b9f926a2ece20b31))
* **consent:** show Topics with what is under them on the Preference page ([#2918](https://github.com/getsphericon/sphericon/issues/2918)) ([05859ad](https://github.com/getsphericon/sphericon/commit/05859ad82d195a91163a5b0a16d5e36a04dc3e5c))
* **console:** give every Add dialog an address ([#3575](https://github.com/getsphericon/sphericon/issues/3575)) ([9ec36ca](https://github.com/getsphericon/sphericon/commit/9ec36ca443542acd4ecfb5dcafc11894a1b4ab9a))
* **console:** list data sources in a table and give each one a resource page ([d5ac626](https://github.com/getsphericon/sphericon/commit/d5ac62666d336c8ff62ef8c35bc86a35966073d8))
* **console:** pick a sending provider from tabs of logos and head its forms with it ([a4cae67](https://github.com/getsphericon/sphericon/commit/a4cae6722df6bfb141c4f14082d4e7939f29a566))
* **console:** show when, recipients and click rate in the broadcast list ([78ddd14](https://github.com/getsphericon/sphericon/commit/78ddd14e717d8d6c0ca2b4b3596811d50e117936))
* **console:** show whether each Automation works on the Automation list ([#3108](https://github.com/getsphericon/sphericon/issues/3108)) ([1eecdc9](https://github.com/getsphericon/sphericon/commit/1eecdc93a96cfc04140e7a4866516f0cbf8765be))
* **demo:** show the Brightpath on-site forms on pages of their own ([4c2073e](https://github.com/getsphericon/sphericon/commit/4c2073ed73fe07ec894682e73a01a0bb8f036e11))
* **dev:** send browser errors with their context to a Sentry local server ([#3277](https://github.com/getsphericon/sphericon/issues/3277)) ([e6a8fca](https://github.com/getsphericon/sphericon/commit/e6a8fca7cb963591ccb7bcc9ba2ead34a8a8c4af))
* display locally served adapter logos in the connections catalog ([f9da18b](https://github.com/getsphericon/sphericon/commit/f9da18ba0b783639848e3bea789dcddebbbd4bfa))
* draw and check a Provider's settings as standard JSON Schema ([#3172](https://github.com/getsphericon/sphericon/issues/3172)) ([2054584](https://github.com/getsphericon/sphericon/commit/2054584800ebcb27513c014af9430bd3505cb596))
* erasure removes the customer from an unsettled store order delivery ([#3504](https://github.com/getsphericon/sphericon/issues/3504)) ([9f7dff3](https://github.com/getsphericon/sphericon/commit/9f7dff3f4e6c77e518a3d20388e3cb5dbe490c20))
* every URL follows resource routing ([#3397](https://github.com/getsphericon/sphericon/issues/3397)) ([0f5b582](https://github.com/getsphericon/sphericon/commit/0f5b5820d872e9926a02f5bb345ec79856b5e36e))
* **forms:** build, publish and measure email capture popups ([#3083](https://github.com/getsphericon/sphericon/issues/3083)) ([139c61e](https://github.com/getsphericon/sphericon/commit/139c61eaf91144e8aff8b568d4f1b353bc5034e3))
* generate the ogen code with every feature that fits each surface ([#3445](https://github.com/getsphericon/sphericon/issues/3445)) ([e336382](https://github.com/getsphericon/sphericon/commit/e33638233bf87e4a2cc09b0e5d641ae84d0f4f8d))
* isolate API contracts and migrate clients to Orval ([#3428](https://github.com/getsphericon/sphericon/issues/3428)) ([a92efff](https://github.com/getsphericon/sphericon/commit/a92efff4373b9c52a8a6229828a34fb9f062e67d))
* link catalog cards to Sphericon setup guides ([2dc9fbc](https://github.com/getsphericon/sphericon/commit/2dc9fbcd55d1b28ffbf30c77e9c9e806f7dd32ea))
* list the served versions in an unknown_api_version refusal, and read back a retired pin ([2704e70](https://github.com/getsphericon/sphericon/commit/2704e70b301fede136247bd6139d36d797795f9c))
* load external providers from the shared catalog ([70a957b](https://github.com/getsphericon/sphericon/commit/70a957bcb3165d681f1ec210feee318a582a722a))
* manage access and delivery for named event source inputs ([1aa8ced](https://github.com/getsphericon/sphericon/commit/1aa8cedaaa4be543303a03fcaef01c1301a1c92c))
* manage sending accounts and connect and verify each Telegram bot separately ([#3111](https://github.com/getsphericon/sphericon/issues/3111)) ([b64064e](https://github.com/getsphericon/sphericon/commit/b64064e50e0abbf1f1bfe0f679bb5ee6589b6afa))
* **mise:** add pr:wait --now and ci:wait for merges and pushes without CI ([#3164](https://github.com/getsphericon/sphericon/issues/3164)) ([eaebf45](https://github.com/getsphericon/sphericon/commit/eaebf453fd9463f8e506f35dc19e720083a1586a))
* **openapi:** check:openapi holds the URL rules of ADR 0330 ([#3450](https://github.com/getsphericon/sphericon/issues/3450)) ([7afaf1f](https://github.com/getsphericon/sphericon/commit/7afaf1fd05a0e57363d1622d7113d83e599fb0f4))
* **orders:** record when a store order delivery settled ([#3500](https://github.com/getsphericon/sphericon/issues/3500)) ([2199dc9](https://github.com/getsphericon/sphericon/commit/2199dc9ffd8519afeaea06697c7d105d36c4bf4c))
* page Connections and setup lists by number and remove the cursor form from lists ([#3544](https://github.com/getsphericon/sphericon/issues/3544)) ([6d5ec7b](https://github.com/getsphericon/sphericon/commit/6d5ec7b46f58625a71410cf238909527233d878f))
* page lists by number on every surface (ADR 0342) ([#3514](https://github.com/getsphericon/sphericon/issues/3514)) ([725f7b1](https://github.com/getsphericon/sphericon/commit/725f7b15cbc45153dfc782084ec241f914bb47e2))
* preserve console selections and recover sender setup after a lost response ([#3154](https://github.com/getsphericon/sphericon/issues/3154)) ([32cba1a](https://github.com/getsphericon/sphericon/commit/32cba1a98a0dd814b32ad43c49f59e508c3d9a06))
* receive Business events and import independent Data source streams ([6247dc8](https://github.com/getsphericon/sphericon/commit/6247dc8121eb36b06ef9a08bd126a1f983204490))
* remove the Segment entry Trigger ([#3545](https://github.com/getsphericon/sphericon/issues/3545)) ([4157f67](https://github.com/getsphericon/sphericon/commit/4157f674e61e091d6542938cba8f3beae0946f05))
* respect Tracker consent and refresh live On-site forms ([#2990](https://github.com/getsphericon/sphericon/issues/2990)) ([dd84dfc](https://github.com/getsphericon/sphericon/commit/dd84dfcf8b94db139fe0184a360593b147d8da5f))
* **rules:** show what a rule does and when it last fired on the list ([75b87ee](https://github.com/getsphericon/sphericon/commit/75b87ee8c044be12acb1fa7508b40199ded99e61))
* **segments:** keep Segment versions and pin one in every use ([#3303](https://github.com/getsphericon/sphericon/issues/3303)) ([86a5ead](https://github.com/getsphericon/sphericon/commit/86a5eadf854059b4f13643dcc1074fa93aa3db5c)), refs [#3279](https://github.com/getsphericon/sphericon/issues/3279) [#3276](https://github.com/getsphericon/sphericon/issues/3276) [#3280](https://github.com/getsphericon/sphericon/issues/3280) [#3281](https://github.com/getsphericon/sphericon/issues/3281) [#3282](https://github.com/getsphericon/sphericon/issues/3282) [#3283](https://github.com/getsphericon/sphericon/issues/3283) [#3284](https://github.com/getsphericon/sphericon/issues/3284) [#3285](https://github.com/getsphericon/sphericon/issues/3285)
* select System events by use, report outcomes and start Automations on Segment entry ([#3107](https://github.com/getsphericon/sphericon/issues/3107)) ([cdf7482](https://github.com/getsphericon/sphericon/commit/cdf7482a6c5656abe35e9a2a9177bb84470f5a41))
* **sending:** drop the Provider enum and guard Provider ids out of the app ([#3350](https://github.com/getsphericon/sphericon/issues/3350)) ([f907eeb](https://github.com/getsphericon/sphericon/commit/f907eeb2d3bd778af31ae01c69be9f0bd185f262))
* **sending:** name the Provider and its error code in callback setup ([#3254](https://github.com/getsphericon/sphericon/issues/3254)) ([39ac245](https://github.com/getsphericon/sphericon/commit/39ac245f42b4af3bfe66b0db7063757079bf43da))
* **sending:** put SMS and Telegram on the generic sender with one hook operation ([#3348](https://github.com/getsphericon/sphericon/issues/3348)) ([035726c](https://github.com/getsphericon/sphericon/commit/035726ce2a09c01a9ae24871eae4422e81a77af3))
* **sending:** sending providers by Provider, built from manifests ([#3332](https://github.com/getsphericon/sphericon/issues/3332)) ([ae3a559](https://github.com/getsphericon/sphericon/commit/ae3a5593b96b90ee0f8bb34991feaa6e2a81d1d3))
* **sending:** set up callbacks for every SMS Provider whose adapter declares it ([#3185](https://github.com/getsphericon/sphericon/issues/3185)) ([bab311f](https://github.com/getsphericon/sphericon/commit/bab311fc44298f5cb213e5103d0fe0877f5a18e8))
* **sending:** settle the review of sending providers by Provider ([#3396](https://github.com/getsphericon/sphericon/issues/3396)) ([0f626eb](https://github.com/getsphericon/sphericon/commit/0f626eb849d02401f603ecf0cdf034b27129d3c6))
* set up a sending Provider on a page of its own ([#3054](https://github.com/getsphericon/sphericon/issues/3054)) ([ddfbf16](https://github.com/getsphericon/sphericon/commit/ddfbf16b44c4fe97b21398286ef4218d269887ba))
* set up sending in one flow and complete onboarding on the first real send ([#3012](https://github.com/getsphericon/sphericon/issues/3012)) ([c6853fb](https://github.com/getsphericon/sphericon/commit/c6853fbd0cb26f9b27ab830668c0471e03b40b02))
* **settings:** explain connection fields, offer known values and link to the setup guide ([16a3b24](https://github.com/getsphericon/sphericon/commit/16a3b24181d4d491bbcb2f36c2c5bed4dec23e14))
* **settings:** manage data source connections by service ([#3301](https://github.com/getsphericon/sphericon/issues/3301)) ([b714691](https://github.com/getsphericon/sphericon/commit/b714691f19a721ff0d6ccfb23e9eeeb1c0f59c14))
* **settings:** split Website, Mobile app, Backend SDKs and HTTP API data sources ([#3347](https://github.com/getsphericon/sphericon/issues/3347)) ([f7b5dba](https://github.com/getsphericon/sphericon/commit/f7b5dba0b1e1223404aee2bfa4c3727877eef87e))
* share provider connections across senders, events and imports ([#2959](https://github.com/getsphericon/sphericon/issues/2959)) ([efd6112](https://github.com/getsphericon/sphericon/commit/efd6112f7966eaa610c99179b29ac9818b564fbf))
* show why a Provider's setup is unsupported ([#3177](https://github.com/getsphericon/sphericon/issues/3177)) ([8fa7904](https://github.com/getsphericon/sphericon/commit/8fa790400da63a417051e36f94a1d3757d15bd4f))
* **team:** admit people by bulk invitations, a join link and join domains on the Team page (ADR 0317, 0318) ([#3314](https://github.com/getsphericon/sphericon/issues/3314)) ([7e32eea](https://github.com/getsphericon/sphericon/commit/7e32eea62109dd2ca927663f7a134db401719fbf))
* the Analytics store answers the Event and Order tests of a Condition ([#3559](https://github.com/getsphericon/sphericon/issues/3559)) ([dd0f172](https://github.com/getsphericon/sphericon/commit/dd0f172002450e82a487c71eb559d69ae74d625a))
* use one catalog for all external Providers ([#3446](https://github.com/getsphericon/sphericon/issues/3446)) ([70a957b](https://github.com/getsphericon/sphericon/commit/70a957bcb3165d681f1ec210feee318a582a722a))
* write human-readable lists with i18next's list formatter ([#3457](https://github.com/getsphericon/sphericon/issues/3457)) ([b05d672](https://github.com/getsphericon/sphericon/commit/b05d67292963f4f73006811318062c8b62150ff0))


### Bug Fixes

* answer an empty list where the contract requires one, and let the Telemetry check read its contract ([6aad830](https://github.com/getsphericon/sphericon/commit/6aad83072b4b34d2e169d99a6da57d01a2a208b8))
* **api:** save an account of a sending Provider with its first sender ([#3410](https://github.com/getsphericon/sphericon/issues/3410)) ([b8296b9](https://github.com/getsphericon/sphericon/commit/b8296b989e5851f9ff34e1b141afaeeaf1d961f7))
* **api:** settle the review of the external API's resource routing ([#3573](https://github.com/getsphericon/sphericon/issues/3573)) ([ad89992](https://github.com/getsphericon/sphericon/commit/ad899921cfffd7c224ba9b44523108282f78a96a))
* **apitokens:** start the invalid token comment with its name ([9593e0e](https://github.com/getsphericon/sphericon/commit/9593e0ea61fc4e5e064ff493e64a87a5fa66a72f))
* **attention:** clear the observation in the transaction that may begin a subscription ([#3286](https://github.com/getsphericon/sphericon/issues/3286)) ([d1ba1f2](https://github.com/getsphericon/sphericon/commit/d1ba1f249adf2ef3eb1140d98ad7c00e61a54358))
* **audit:** declare the Integration key rotation's audit actions in the contract ([#3592](https://github.com/getsphericon/sphericon/issues/3592)) ([dfc16dc](https://github.com/getsphericon/sphericon/commit/dfc16dcd092c1aba52aba9c5c5486c6a70aaaa83))
* **auth:** show password refusals under the field and preserve both entries ([#3021](https://github.com/getsphericon/sphericon/issues/3021)) ([7f4f92c](https://github.com/getsphericon/sphericon/commit/7f4f92cd9eee5c8997181fc2a7f2a552d43bc458))
* **auth:** show sign-in and authenticator errors under the named fields ([#2963](https://github.com/getsphericon/sphericon/issues/2963)) ([cc790d3](https://github.com/getsphericon/sphericon/commit/cc790d32f6ef29c3db05836223e109509b0cb5d9))
* **automations:** decide a Segment trigger's entry rule in one place ([#3116](https://github.com/getsphericon/sphericon/issues/3116)) ([32a774f](https://github.com/getsphericon/sphericon/commit/32a774f7d55c8afcb03c80a6930b03d23373244d))
* **automations:** end an Enrollment whose step gives up ([#3600](https://github.com/getsphericon/sphericon/issues/3600)) ([cd779dc](https://github.com/getsphericon/sphericon/commit/cd779dc33986783d113f30123904b1fb29782944))
* **automations:** mask the signing secret of an HTTP step ([dc81f8c](https://github.com/getsphericon/sphericon/commit/dc81f8ca7c10fd0fa055feedfaf57152f8a75fae))
* **automations:** name the Topic a Record opt-out step lacks ([f5ac78a](https://github.com/getsphericon/sphericon/commit/f5ac78a3320ac881f18edf87a106284e1a6309b0))
* **automations:** read Steps inside forks in the report, and review the draft Publish arms ([#3033](https://github.com/getsphericon/sphericon/issues/3033)) ([835b0c9](https://github.com/getsphericon/sphericon/commit/835b0c91d088d79e20e6433903838adc4593a36d))
* **automations:** respect entry and ending rules and keep reports and previews accurate ([#2988](https://github.com/getsphericon/sphericon/issues/2988)) ([7532fe9](https://github.com/getsphericon/sphericon/commit/7532fe964513041d4ca81190eeb9e3da22ec6635))
* **broadcasts:** enforce bounce holds, freeze local audiences and report scheduling refusals ([#2989](https://github.com/getsphericon/sphericon/issues/2989)) ([607f613](https://github.com/getsphericon/sphericon/commit/607f61342e699c31b93542a93ee546db5ffc3d35))
* **broadcasts:** link the audience's Segment on the report ([6c1d4c7](https://github.com/getsphericon/sphericon/commit/6c1d4c7005a37f3907e819297dca6eec24225c17))
* **broadcasts:** show the audience beside the status and drop it from the list ([cf9fb79](https://github.com/getsphericon/sphericon/commit/cf9fb79798efa3c08f7dcaa24d2b6ec8cbeee917))
* check OAuth resources and provider guides against their manifests ([f69ae0b](https://github.com/getsphericon/sphericon/commit/f69ae0b2ddd273ec11840f1da0fc12fc9484ede3))
* **ci:** route contract test email to a local Mailpit relay ([#3022](https://github.com/getsphericon/sphericon/issues/3022)) ([a3158a4](https://github.com/getsphericon/sphericon/commit/a3158a4bec937c78be4733fdb79cafef0188bbca)), refs [#2916](https://github.com/getsphericon/sphericon/issues/2916)
* **ci:** scan the lockfiles without Go call analysis ([#3330](https://github.com/getsphericon/sphericon/issues/3330)) ([2508ad5](https://github.com/getsphericon/sphericon/commit/2508ad5de810c785341f57a9785f67f16622f1fc))
* **condition:** scope subqueries to the Workspace and stop counts at the bound ([#3542](https://github.com/getsphericon/sphericon/issues/3542)) ([99658b8](https://github.com/getsphericon/sphericon/commit/99658b89befbbccfd631557513def91e40cb45b7))
* **connections:** ask a service about a subscription with no transaction open ([#3603](https://github.com/getsphericon/sphericon/issues/3603)) ([8f0dd1a](https://github.com/getsphericon/sphericon/commit/8f0dd1a0ab605967562b616dd4e5b3071331e239))
* **console:** clear the region an SMS sender shows when its Connection changes ([#3056](https://github.com/getsphericon/sphericon/issues/3056)) ([3bfe751](https://github.com/getsphericon/sphericon/commit/3bfe751a444be1688b261d3fdc42350aeea27fcf))
* **console:** offer archived Topics and Automations a saved opt-out Action or Step names ([#3013](https://github.com/getsphericon/sphericon/issues/3013)) ([9e814f9](https://github.com/getsphericon/sphericon/commit/9e814f945f6143f8491893867aee235485fb8011))
* **console:** put Send test event beside the webhook actions chevron ([5e269c5](https://github.com/getsphericon/sphericon/commit/5e269c59c6d1ac64124af1253b10130cc93d20ff))
* **console:** remove the webhook back link and compact the copy button ([4f2b79e](https://github.com/getsphericon/sphericon/commit/4f2b79ed239c85e6a90abcead373c8a27caf0475))
* **console:** save an edited sender on an SMS, SES or Telegram Connection ([#3028](https://github.com/getsphericon/sphericon/issues/3028)) ([a46d70a](https://github.com/getsphericon/sphericon/commit/a46d70ac0259d8e018782e19da4fa22ce0f42b53))
* **console:** simplify webhook rows and move secret copying to the endpoint page ([#3057](https://github.com/getsphericon/sphericon/issues/3057)) ([abd6163](https://github.com/getsphericon/sphericon/commit/abd61630c3a3b2bad453c6e06ab2b46723dd1d91))
* **contacts:** import a store's customer without a phone it cannot take ([9438427](https://github.com/getsphericon/sphericon/commit/9438427713203991ec9e208381d5dd8e16316c91))
* **contacts:** keep the import preview reachable by keyboard while a save is pending ([#3182](https://github.com/getsphericon/sphericon/issues/3182)) ([cf3f7c7](https://github.com/getsphericon/sphericon/commit/cf3f7c7f3561682041941df63006adc8002e67ff)), refs [#3175](https://github.com/getsphericon/sphericon/issues/3175)
* count complete SMS characters per segment and validate DKIM records before matching keys ([#3113](https://github.com/getsphericon/sphericon/issues/3113)) ([48cfaa3](https://github.com/getsphericon/sphericon/commit/48cfaa35eab89a7e3d0c77e6ffc732884e209e8c))
* **deps:** take integrations' SMTP auth discovery, typed Telegram updates and SES account refusals ([863d275](https://github.com/getsphericon/sphericon/commit/863d275e57446ca551a5737996160943c6334722))
* **dev:** cap Caddy's connections to Vite so the first load does not fail ([705a812](https://github.com/getsphericon/sphericon/commit/705a8125eee78c84d82da1dad4f36e177364d23d))
* **dev:** forward the browser's errors to the dev log and show them in the errors pane ([#3232](https://github.com/getsphericon/sphericon/issues/3232)) ([23ad518](https://github.com/getsphericon/sphericon/commit/23ad518778bac1ac5e6a5d127154d788a95c7fb6))
* **dev:** keep the Sentry local server from reporting its own spans to itself ([a7736be](https://github.com/getsphericon/sphericon/commit/a7736be8f9edd55d0bec9ed17da0dfecd90be52c))
* **dev:** make dev readiness, stack errors and the sign-in recipe agent-friendly ([#3169](https://github.com/getsphericon/sphericon/issues/3169)) ([bdfb5d9](https://github.com/getsphericon/sphericon/commit/bdfb5d98c366d7dd060341ef767114589080c23a))
* **dev:** register the daemons before dev reads their status and logs ([c477484](https://github.com/getsphericon/sphericon/commit/c4774842344215d29a4190fc5c96b6c973d6d85e))
* **dev:** serve the TanStack Devtools fonts from the dev server ([a65f9d9](https://github.com/getsphericon/sphericon/commit/a65f9d9ffbbfe396f78dd9f8a5fdec3b73775659))
* **emails:** answer a provider that did not take a transactional send with 503 ([#3337](https://github.com/getsphericon/sphericon/issues/3337)) ([ac51763](https://github.com/getsphericon/sphericon/commit/ac5176337d203f34ac4d17c83b1a974d5778191c))
* **erasure:** let work already running finish and remove the consumer's Contact lock ([#3412](https://github.com/getsphericon/sphericon/issues/3412)) ([65b7e1b](https://github.com/getsphericon/sphericon/commit/65b7e1bc06269c55112c3623980b46fa0974b1c5))
* **erasure:** read the erased Contact through the job runner and drop the purge's tests ([#3548](https://github.com/getsphericon/sphericon/issues/3548)) ([474460a](https://github.com/getsphericon/sphericon/commit/474460a7e07806da11d7ba31934506f7ca42dce2))
* **events:** make telegram.unbound a record with the cause in via ([#3349](https://github.com/getsphericon/sphericon/issues/3349)) ([e2110ca](https://github.com/getsphericon/sphericon/commit/e2110caeea73fc90f8852f23afc8a1c70b622d10))
* **events:** record an Erasure's anonymization and derive contact enrichment from one change set ([#3145](https://github.com/getsphericon/sphericon/issues/3145)) ([67fc86b](https://github.com/getsphericon/sphericon/commit/67fc86bb0aa37fb572b1187b28f1ebd924ece17f))
* **events:** send no webhook or Notice for an event of an erased Contact ([#3395](https://github.com/getsphericon/sphericon/issues/3395)) ([9d33e4f](https://github.com/getsphericon/sphericon/commit/9d33e4fc4e5fe4f61745236a3d62d19bc50aeded))
* finish the resource routing rules after review ([#3459](https://github.com/getsphericon/sphericon/issues/3459)) ([fca9959](https://github.com/getsphericon/sphericon/commit/fca9959da31f1d46d7fe12b44791fd35e9b0e374))
* **fixtures:** give ConnectionAcmeDeleted an id of its own ([a1acf23](https://github.com/getsphericon/sphericon/commit/a1acf2387c084e1fce2683c18fae05d9844ac8d2))
* **fixtures:** satisfy the linters in the default SMS rules of fixture Workspaces ([#3299](https://github.com/getsphericon/sphericon/issues/3299)) ([b622aa5](https://github.com/getsphericon/sphericon/commit/b622aa5160aefcab662bee45cb6e3a884f9ee892))
* follow the renamed operations in the MCP and audit tests ([#3447](https://github.com/getsphericon/sphericon/issues/3447)) ([30f4cf7](https://github.com/getsphericon/sphericon/commit/30f4cf7d9b376265c80a119e2856995ab1bd7764))
* **forms:** take internationalized email addresses, and refuse a mistyped one at password recovery ([#2992](https://github.com/getsphericon/sphericon/issues/2992)) ([48bdb11](https://github.com/getsphericon/sphericon/commit/48bdb11880c1f19050b43fe28fd95f4139f78d8e))
* **forms:** validate client event IDs through the visitor module ([55c1521](https://github.com/getsphericon/sphericon/commit/55c15216dadaf37863754abd76d348846ff21ea6))
* hide the redundant sending domains toolbar title ([3e611b4](https://github.com/getsphericon/sphericon/commit/3e611b4f8d45a152b10e8d523fd1ab98f52aaace))
* hold main's lint after the resource routing change ([#3429](https://github.com/getsphericon/sphericon/issues/3429)) ([3c92a37](https://github.com/getsphericon/sphericon/commit/3c92a377ab9d8ddc687e715df9eb907d1ad3c1bc))
* import store subscriptions and activate data source connections ([e712753](https://github.com/getsphericon/sphericon/commit/e712753e445c0c3fc878d0d49491b624e38a4a97))
* **integrations:** resume sending once a Connection gets new credentials ([b64bac9](https://github.com/getsphericon/sphericon/commit/b64bac9a17325a378e58649b451dfa75d431bd46))
* **integrations:** warn once when a provider quota lookup starts failing ([0a0f038](https://github.com/getsphericon/sphericon/commit/0a0f038cd60d775875750c06093fb55a17b27578))
* keep a Problem's optional lists absent, and drop the version tests the contract cannot serve ([05f60e5](https://github.com/getsphericon/sphericon/commit/05f60e5d57ebdae6b3a31fd0baf394a88c518ac2))
* keep optional lists null and hold main's lint after the ogen naming change ([#3448](https://github.com/getsphericon/sphericon/issues/3448)) ([80d71ce](https://github.com/getsphericon/sphericon/commit/80d71ced0140ad8f95c69b7656f4f8c723bc43ba))
* **logging:** do not log a request its client abandoned as an error ([#3574](https://github.com/getsphericon/sphericon/issues/3574)) ([eaf7e21](https://github.com/getsphericon/sphericon/commit/eaf7e21b8b7f877bd0687a4490aef72b9eed11f6))
* **logs:** keep recorded outcomes of the application out of the error log ([#3267](https://github.com/getsphericon/sphericon/issues/3267)) ([dac79eb](https://github.com/getsphericon/sphericon/commit/dac79eb837bf2fd449b9916c96bd415a993a1ef6))
* **messaging:** set one-click unsubscribe through go-mail; send Telegram member updates whole in tests ([#3460](https://github.com/getsphericon/sphericon/issues/3460)) ([0b94171](https://github.com/getsphericon/sphericon/commit/0b941714c35e59b644be90f78637e4cc1cd36c31))
* name pnpm's agent skill directory in the environment ([#3344](https://github.com/getsphericon/sphericon/issues/3344)) ([2a1f2e4](https://github.com/getsphericon/sphericon/commit/2a1f2e482897cc8523ef35b52efa6833476c433d))
* name the message-links import and stop shadowing the sms package ([#3157](https://github.com/getsphericon/sphericon/issues/3157)) ([d89c5fa](https://github.com/getsphericon/sphericon/commit/d89c5fa277d2988bdf4c18a963b1992ed730a619))
* **onsite-forms:** call the create dialog an on-site form, not an email popup ([60a8e82](https://github.com/getsphericon/sphericon/commit/60a8e8289134f1edc84325e32426524ee5b8a899))
* **onsite-forms:** refuse a new address at a domain that cannot receive mail ([#3359](https://github.com/getsphericon/sphericon/issues/3359)) ([9baad42](https://github.com/getsphericon/sphericon/commit/9baad42197e33a69d77330faa5fc77f7ba93e6da))
* **orders:** keep the provider contract out of the stateless ordercustomer rule ([#3517](https://github.com/getsphericon/sphericon/issues/3517)) ([1115124](https://github.com/getsphericon/sphericon/commit/1115124c7651eb03a9b7c828490724a4648421bd))
* **overview:** show a done sending step without its senders ([7ef5ab4](https://github.com/getsphericon/sphericon/commit/7ef5ab4b1a2d72aa5ecea3d87297b42039ba068b))
* preserve catalog filters on return and clarify unavailable connections ([0769d45](https://github.com/getsphericon/sphericon/commit/0769d456a5892e567f3175928963c2be8a1576ec))
* preserve same-key staff holds and correct data source checks ([#3313](https://github.com/getsphericon/sphericon/issues/3313)) ([7a94b92](https://github.com/getsphericon/sphericon/commit/7a94b92ce9d4ab51d1574b0e18469f84fc8574aa))
* read a Staff hold through its Input and the default Send cap through suspension ([#3461](https://github.com/getsphericon/sphericon/issues/3461)) ([a0aaf30](https://github.com/getsphericon/sphericon/commit/a0aaf300bb4bfba3f1e7ad31756cee74bf045ee3))
* refuse a bad order event cursor with the module's own refusal ([4c4d9a3](https://github.com/getsphericon/sphericon/commit/4c4d9a3f3af373b6cd3debe252e60351fbe1ce6a))
* refuse non-idempotency cases without 422 and tidy [#3233](https://github.com/getsphericon/sphericon/issues/3233) leftovers ([#3274](https://github.com/getsphericon/sphericon/issues/3274)) ([d9be832](https://github.com/getsphericon/sphericon/commit/d9be83231be17d03e84c7c8136e6d869832a7873))
* remove obsolete list converter directives from both API surfaces ([fa3e602](https://github.com/getsphericon/sphericon/commit/fa3e60291e5be71015856bbf4a43e044ded8522f))
* resolve nightly API failures and stabilize concurrent and browser tests ([#2994](https://github.com/getsphericon/sphericon/issues/2994)) ([6564a81](https://github.com/getsphericon/sphericon/commit/6564a81818eb46b1f548faa50e410645a22b5cb2))
* respect source refusal ownership and channel exhaustiveness ([121b3f3](https://github.com/getsphericon/sphericon/commit/121b3f3c0697d6a46316eeebea349d0643d1a48a))
* **rules:** offer no Automation a date starts in an Enroll Action ([e157c9d](https://github.com/getsphericon/sphericon/commit/e157c9d06dfd7a6e48e354c02e1abe030601bbac))
* say so when the app's modules fail to load instead of a blank page ([ee631b2](https://github.com/getsphericon/sphericon/commit/ee631b285b7538a32fe0877a60ac17b1d8eeadd7))
* schedule quota checks only for providers that request them ([#2993](https://github.com/getsphericon/sphericon/issues/2993)) ([98f25e8](https://github.com/getsphericon/sphericon/commit/98f25e8f41b623f94dee701880c1d902301fc66e))
* **segments:** index Segment version's token with its Workspace and name the segments path ([b342e3b](https://github.com/getsphericon/sphericon/commit/b342e3b69ada02ea40291fe9d41345afd189be7f))
* **segments:** show a Segment's lists as tabs and keep its Condition off the status line ([aaf57a7](https://github.com/getsphericon/sphericon/commit/aaf57a772cbd4be7680a0e4cd5677c895f704197))
* **segments:** write the counts of the Segment uses notice with the number format ([52670b4](https://github.com/getsphericon/sphericon/commit/52670b479df7d325957b3ad88e66cd4c92f83341))
* **sending-domains:** read the From of an Integration whose account cannot send ([#3353](https://github.com/getsphericon/sphericon/issues/3353)) ([42a457e](https://github.com/getsphericon/sphericon/commit/42a457ef47fe0b87795e4c20861815c2eaf54836))
* **sending:** activate a Built-in provider that has no account schema ([#3346](https://github.com/getsphericon/sphericon/issues/3346)) ([591fbbe](https://github.com/getsphericon/sphericon/commit/591fbbe006c07f1fa75028ba984f233373550c6e))
* **sending:** drop the unused new-secret bound now that a Provider's schema checks its secrets ([#3343](https://github.com/getsphericon/sphericon/issues/3343)) ([1fc52b7](https://github.com/getsphericon/sphericon/commit/1fc52b789267825dd5c092e00c39d7bd79aa4e9e))
* **sending:** hold a send with no Integration in tests as in production ([#3398](https://github.com/getsphericon/sphericon/issues/3398)) ([379752a](https://github.com/getsphericon/sphericon/commit/379752a589c469c152582beab60580751ccf40fd))
* **sending:** hold the Send route of an Integration whose config builds no sender ([#3393](https://github.com/getsphericon/sphericon/issues/3393)) ([f9cbe89](https://github.com/getsphericon/sphericon/commit/f9cbe892779bb5ebc6f3242014ef7e2941795811))
* **sending:** keep a Sending domain's envelope when its read is held back ([#3604](https://github.com/getsphericon/sphericon/issues/3604)) ([e20d55c](https://github.com/getsphericon/sphericon/commit/e20d55cf208dd7522534254a3696e28ad81535af))
* **sending:** log a provider kept off by the compatibility check once, not every minute ([2e3f9fa](https://github.com/getsphericon/sphericon/commit/2e3f9fa7252a25773e0815d4a6b86d9af7a3a070))
* **sending:** make main green after the review fixes of sending providers ([#3399](https://github.com/getsphericon/sphericon/issues/3399)) ([286a714](https://github.com/getsphericon/sphericon/commit/286a7148b25fc44b217c5fe7e3d94184fce9c87b))
* **sending:** retry a deferred confirmation email and Preference link by the one policy ([#3055](https://github.com/getsphericon/sphericon/issues/3055)) ([3192d7e](https://github.com/getsphericon/sphericon/commit/3192d7e1e45ae7cf6722c1c20caa071d9c901507))
* **sending:** wait out a live claim on the last attempt of a queued send ([#3534](https://github.com/getsphericon/sphericon/issues/3534)) ([24a3efc](https://github.com/getsphericon/sphericon/commit/24a3efc7669d87d3c4bb76f24b43d1b5a16d2779))
* serialize a cyclic event on the TanStack devtools bus ([#3345](https://github.com/getsphericon/sphericon/issues/3345)) ([b6458f9](https://github.com/getsphericon/sphericon/commit/b6458f9bfc83d0d23dc7d03557600626be3f59cd))
* **ses:** keep the cause of a failed provider check in its error ([7bbedec](https://github.com/getsphericon/sphericon/commit/7bbedecf6704671024442b6b8a75470b045b1f52))
* **settings:** word the missing identity secret notice for every source, not the site ([7a1fc52](https://github.com/getsphericon/sphericon/commit/7a1fc52d54394caa1b82b70ebd893659b3ef70da))
* settle the checks and tests the page-number lists broke ([#3546](https://github.com/getsphericon/sphericon/issues/3546)) ([82fbcb5](https://github.com/getsphericon/sphericon/commit/82fbcb5882cd82538de89ae47cfe1f92a0e1f344))
* settle the code review of page-number lists (ADR 0342) ([#3572](https://github.com/getsphericon/sphericon/issues/3572)) ([883637f](https://github.com/getsphericon/sphericon/commit/883637f4082854f4026cfa6c4660c1f6a6505264))
* share message link detection and SMS measurement across the editor and server ([#3119](https://github.com/getsphericon/sphericon/issues/3119)) ([ec7efa4](https://github.com/getsphericon/sphericon/commit/ec7efa497667c9e8e734bd1b251f4a3da1a3fea6))
* simplify connection catalog filters and align card actions ([ae362f8](https://github.com/getsphericon/sphericon/commit/ae362f82d26db1e50283ec21aa8b6c2b45132872))
* stay silent when a passkey prompt is cancelled in account security ([#3452](https://github.com/getsphericon/sphericon/issues/3452)) ([375dc92](https://github.com/getsphericon/sphericon/commit/375dc92b263fb901ef352ea51075b58a49d22c52))
* **team:** show an invite address over the length cap on the addresses field ([#3352](https://github.com/getsphericon/sphericon/issues/3352)) ([e714d6a](https://github.com/getsphericon/sphericon/commit/e714d6a4016b985c9cec26c20e90809f28c399b0))
* **testhelper:** give the captured mail the echo headers of the sender it stands in for ([f56baee](https://github.com/getsphericon/sphericon/commit/f56baee8b1f2390b66000571e28897f7fab7bea5))
* **topics:** review findings of spec [#2845](https://github.com/getsphericon/sphericon/issues/2845) ([#2921](https://github.com/getsphericon/sphericon/issues/2921)) ([7fbb217](https://github.com/getsphericon/sphericon/commit/7fbb217f71c99bddbd32bf6c84c427897dc2d4f9))
* turn the nightly green and keep its failures readable ([#3179](https://github.com/getsphericon/sphericon/issues/3179)) ([877c147](https://github.com/getsphericon/sphericon/commit/877c14718e0243d4e057c578a264eecb9bdd9920))
* **ui:** open the privacy request lookup in a modal ([#3305](https://github.com/getsphericon/sphericon/issues/3305)) ([04b8e8a](https://github.com/getsphericon/sphericon/commit/04b8e8a04720b48d1e56cbc07c6108d19474aac9))
* use a documentation icon and right-align catalog actions ([9d6f212](https://github.com/getsphericon/sphericon/commit/9d6f212cf2a0db1c6704e172d0177d23b7ac8fe8))
* use library features for media type, postal codes, GitHub emails, list text and passkeys ([#3456](https://github.com/getsphericon/sphericon/issues/3456)) ([83703dc](https://github.com/getsphericon/sphericon/commit/83703dc6cb3b2aad02469090514a7d698ca6cccc))
* validate event decoders and keep late delivery timestamps inside the outcome latch ([8615d74](https://github.com/getsphericon/sphericon/commit/8615d742d32f06d5db612fe6ff9a0b02d952d1e6))
* **webhooks:** carry the Guard in the write's input and give the tests' writes their reason ([#3304](https://github.com/getsphericon/sphericon/issues/3304)) ([ac8149c](https://github.com/getsphericon/sphericon/commit/ac8149cb5fcba74903053659384f64cec408f475))


### Performance Improvements

* read independent queries in parallel and drop avoidable per-call work ([202e461](https://github.com/getsphericon/sphericon/commit/202e46100d4c274fa48a593bcc640f333e49457a))
* read independent queries in parallel, memoise number format, drop onig.wasm ([#3451](https://github.com/getsphericon/sphericon/issues/3451)) ([202e461](https://github.com/getsphericon/sphericon/commit/202e46100d4c274fa48a593bcc640f333e49457a))


### Miscellaneous Chores

* **db:** collapse the application migrations into one baseline a third time ([#3602](https://github.com/getsphericon/sphericon/issues/3602)) ([49fb7f5](https://github.com/getsphericon/sphericon/commit/49fb7f511e6af413f495faa5bcdc4e2feb14033c))


### Code Refactoring

* **events:** drop decode aliases of retired event names ([#3230](https://github.com/getsphericon/sphericon/issues/3230)) ([0abe070](https://github.com/getsphericon/sphericon/commit/0abe070cc5ba9ce85c85417d881ba07c5eeac964))
* page order event history by cursor and use Orval's generated options throughout ([1c0d835](https://github.com/getsphericon/sphericon/commit/1c0d835d8bf3344ab5f89b8b1161920187d6994f))
* page order event history by cursor and use Orval's generated options throughout ([#3479](https://github.com/getsphericon/sphericon/issues/3479)) ([1c0d835](https://github.com/getsphericon/sphericon/commit/1c0d835d8bf3344ab5f89b8b1161920187d6994f))
* **sending:** switch on the callback result case instead of checking the other fields are empty ([#3117](https://github.com/getsphericon/sphericon/issues/3117)) ([14e702c](https://github.com/getsphericon/sphericon/commit/14e702c8f788615232e5d983f62490946324a2ad))
* split the preference grant in the contract and finish the review's typing ([2aa9db7](https://github.com/getsphericon/sphericon/commit/2aa9db74197d71cc8c2ed3b150c50531bd89e37a))
* type the path preview, timeline and provider catalog fields ([b0bca5f](https://github.com/getsphericon/sphericon/commit/b0bca5f4a1504ad4ddee0774873c9a389510ced4))
* type the provider setup, connection check, preview skip reason and erasure identifier ([6e73114](https://github.com/getsphericon/sphericon/commit/6e7311423a9c6013157aa1337b9ccac326870f63))

## [0.17.0](https://github.com/getsphericon/sphericon/compare/v0.16.0...v0.17.0) (2026-12-16)


### ⚠ BREAKING CHANGES

* **consent:** add a Destination Preference page ([#2912](https://github.com/getsphericon/sphericon/issues/2912))
* **automations:** make email opt-out exits explicit ([#2917](https://github.com/getsphericon/sphericon/issues/2917))
* an email opt-out recorded through the API or MCP without `sendingSource` is refused with a 400 where it used to be recorded as `broadcasts`. Upgrade: name the `sendingSource` (`broadcasts`, an Automation or `everything`) in every email `POST /unsubscribes` or `unsubscribes_create` call; SMS and Telegram calls need no change.
* **automations:** Automation reports expose delivery and engagement in Channel-specific blocks. Upgrade: Read the report's channels array and switch on channel. Read Step metrics from figures.
* **sending:** Previously issued signed unsubscribe and confirmation links are rejected. Upgrade: Issue fresh unsubscribe or confirmation links where they are still needed.
* **broadcasts:** SPHERICON_ABUSE_WARN_COMPLAINT_PERCENT and SPHERICON_ABUSE_WARN_BOUNCE_PERCENT are removed, and the warning's limits are fixed. Upgrade: remove SPHERICON_ABUSE_WARN_COMPLAINT_PERCENT and SPHERICON_ABUSE_WARN_BOUNCE_PERCENT from the environment. The warning now reads the last 7 days with its own fixed limits in every install, and the freeze keeps its own variables.
* **smtp:** a public SMTP relay that offers no STARTTLS stops receiving mail, and port 25 is dialled as 25, no longer as 587 first. Upgrade: check each relay on a public address that an SMTP Integration or SPHERICON_SMTP_HOST names without a password, before upgrading: `openssl s_client -starttls smtp -connect <host>:<port>` must connect. If it finds no STARTTLS, turn TLS on at the relay or use one that has it. A relay on a loopback or private address needs nothing. Where port 25 is configured and the network blocks it, set 587.
* **automations:** deactivating an Automation ends its active Enrollments (`exited`) instead of letting them finish, and the answer gains `ended`. Upgrade: to stop new Enrollments while the ones in an Automation walk on, there is no replacement; deactivate only when those in it should stop too.

### Features

* add sending guidance and safeguards for marketing email ([#2905](https://github.com/getsphericon/sphericon/issues/2905)) ([c47eb2d](https://github.com/getsphericon/sphericon/commit/c47eb2d7916ac85182ac1d9ac07011f464ab17e6))
* **attention:** a Quiet Event source is a Needs attention item ([#2909](https://github.com/getsphericon/sphericon/issues/2909)) ([83413f9](https://github.com/getsphericon/sphericon/commit/83413f9d83967a7e02381bb0540ce3552066d17a))
* **automations:** add Enrollment timelines and Path previews ([#2922](https://github.com/getsphericon/sphericon/issues/2922)) ([f3494a0](https://github.com/getsphericon/sphericon/commit/f3494a03f3b1da1f920eea65e34cbe8be9dca6ce))
* **automations:** deactivating an automation ends its enrollments in flight (ADR 0212) ([#2828](https://github.com/getsphericon/sphericon/issues/2828)) ([0dbb78b](https://github.com/getsphericon/sphericon/commit/0dbb78b7a6813b4f65f4095491ea795580183d54))
* **automations:** make email opt-out exits explicit ([#2917](https://github.com/getsphericon/sphericon/issues/2917)) ([fa86819](https://github.com/getsphericon/sphericon/commit/fa86819001461c44c207eb79369bac95ea0b97dd))
* **automations:** warn about structure and report by Channel and Step ([#2901](https://github.com/getsphericon/sphericon/issues/2901)) ([13bc85b](https://github.com/getsphericon/sphericon/commit/13bc85bb3d2038c16485aba7827e0294bf3a8caf))
* **broadcasts:** hold a bouncing Broadcast, review it fully, warn in all installs (ADR 0269, 0272, 0273) ([#2846](https://github.com/getsphericon/sphericon/issues/2846)) ([56b0ad0](https://github.com/getsphericon/sphericon/commit/56b0ad0f35f4741a86cc6954f03f460620c0c283))
* **consent:** add a Destination Preference page ([#2912](https://github.com/getsphericon/sphericon/issues/2912)) ([69a483a](https://github.com/getsphericon/sphericon/commit/69a483a045fb3fda73ffe436d798efbcfab9ac33))
* **consent:** state a list's consent, lift an API opt-out, carry a Confirmation to a new address ([#2863](https://github.com/getsphericon/sphericon/issues/2863)) ([c5fad36](https://github.com/getsphericon/sphericon/commit/c5fad366ba72ff80fb5b34bf3594f5c88b5c255e))
* **console:** an Automation's refused Save shows each error at its field (ADR 0203) ([#2843](https://github.com/getsphericon/sphericon/issues/2843)) ([3cf6a20](https://github.com/getsphericon/sphericon/commit/3cf6a20fc25d1b9b0a1a4af96e8e3537da9b0cae))
* **contacts:** add Segment Erasure and require CSV column decisions ([#2902](https://github.com/getsphericon/sphericon/issues/2902)) ([2ce5a4d](https://github.com/getsphericon/sphericon/commit/2ce5a4d4f8a7f73af2d9556aba8ee8b470875338))
* match an Event list by one qualifying element ([#2906](https://github.com/getsphericon/sphericon/issues/2906)) ([00adb1d](https://github.com/getsphericon/sphericon/commit/00adb1dbd42482fb109acbfff0909e45cfa49ca6))
* opt out of a Topic, and record an opt-out as an Action (ADR 0276, 0277) ([#2860](https://github.com/getsphericon/sphericon/issues/2860)) ([b77ff26](https://github.com/getsphericon/sphericon/commit/b77ff26aebf99553e361a57d0454d176103094d2))
* report ingest health and enforce marketing email arming policy ([c47eb2d](https://github.com/getsphericon/sphericon/commit/c47eb2d7916ac85182ac1d9ac07011f464ab17e6))
* **sending:** say where DMARC reports go and that p=none is a start ([#2867](https://github.com/getsphericon/sphericon/issues/2867)) ([94a8ebe](https://github.com/getsphericon/sphericon/commit/94a8ebe9ce2a3bb98a41256bbbe283635e40ad6c))
* **sms:** add SMS over HTTP and content refusal Holds ([#2904](https://github.com/getsphericon/sphericon/issues/2904)) ([4835a75](https://github.com/getsphericon/sphericon/commit/4835a75e3d49991732d2c9be8a4aa6456dda61b8))
* **ui:** one alert for a hold, and what needs attention in the navigation ([#2842](https://github.com/getsphericon/sphericon/issues/2842)) ([dd31b72](https://github.com/getsphericon/sphericon/commit/dd31b729ca0151415c6cf9a9c05ab25b6581eb9a))


### Bug Fixes

* align arming and receipt tests with live fixture rules ([f78b8db](https://github.com/getsphericon/sphericon/commit/f78b8db3486ff38f9dc9e3f896374ed93b707e38))
* **automations:** show a refused awaited event at its row (ADR 0203) ([#2865](https://github.com/getsphericon/sphericon/issues/2865)) ([6d73197](https://github.com/getsphericon/sphericon/commit/6d7319706ec8653dbfe4a71aa1e5f58eeeb4a03e))
* **automations:** validate scoped opt-out fixtures and copy ([ba30430](https://github.com/getsphericon/sphericon/commit/ba304306c9e37ec809769d7f0aad676a8316bbc9))
* complete the previously scheduled Broadcast fixture ([9fdcc27](https://github.com/getsphericon/sphericon/commit/9fdcc277950fc177b25e0dd04a4eed632898a105))
* **forms:** show the form's own error for an empty required field, not the browser's ([#2301](https://github.com/getsphericon/sphericon/issues/2301)) ([d8beef2](https://github.com/getsphericon/sphericon/commit/d8beef20c1375444519198de99375232b80da44d))
* refuse a Test send its provider does not take, and repair the nightly's tests ([#2908](https://github.com/getsphericon/sphericon/issues/2908)) ([f380bc6](https://github.com/getsphericon/sphericon/commit/f380bc6ad1f8cdb496e19a863bfed1d58425c8bb))
* satisfy Go lint for the marketing arming policy ([3fc3684](https://github.com/getsphericon/sphericon/commit/3fc3684e46f7ffdfcdfc0972e30bb2fa1aba12c8))
* **sending:** seal Destination tokens in mailed links ([#2903](https://github.com/getsphericon/sphericon/issues/2903)) ([d6fa611](https://github.com/getsphericon/sphericon/commit/d6fa61175ead174b64b9a076e93a0849793bdbe3))
* **settings:** clarify what confirmed opt-in proves ([#2919](https://github.com/getsphericon/sphericon/issues/2919)) ([b3379e5](https://github.com/getsphericon/sphericon/commit/b3379e53e9128c05ece752b01514a87f4a50fc16))
* **smtp:** mail to a public SMTP host is always encrypted (ADR 0271) ([#2841](https://github.com/getsphericon/sphericon/issues/2841)) ([57f7926](https://github.com/getsphericon/sphericon/commit/57f7926e1cae0c2470661c89620eb0494a1cfcdb))
* supply tracking defaults in the arming workspace fixtures ([e8662b2](https://github.com/getsphericon/sphericon/commit/e8662b2647eddb82e7e41abcaa4cc2994276e9a7))
* use shared Topic options in sending forms ([9f94841](https://github.com/getsphericon/sphericon/commit/9f948416ae569b458659cbbb715f5f8856772f8d))
* use the armed workspace credentials in the Passkey test ([7562772](https://github.com/getsphericon/sphericon/commit/7562772a15dd84864c2547bb10c593add400a041))

## [0.16.0](https://github.com/getsphericon/sphericon/compare/v0.15.0...v0.16.0) (2026-12-15)


### ⚠ BREAKING CHANGES

* **conditions:** a Condition's moment test takes `day` (YYYY-MM-DD) in place of `at`. Upgrade: send `day` instead of `at` in a Condition's moment test. Stored Conditions are not migrated, and one that still holds `at` fails to load: install on a new database, or before upgrading remove the before and after date tests from every Segment, Rule, Automation, Broadcast series and scheduled Broadcast, and add them again after.
* **sending:** the migration drops the Integration's preset and params_encrypted columns, which v0.15.0 stopped reading. Upgrade: upgrade a database of v0.14.0 or earlier straight to this release, not to v0.15.0, and run sphericon migrate; the same command repairs a database already upgraded to v0.15.0. Then set each Integration's inbound adapter and its settings in the console or through inbound in the API.
* **sending:** the event-publishing form refuses a bare SES event with an `eventId`. Upgrade: let the EventBridge API destination post the whole event, with no input path or transformer; a forwarder of your own posts `{"id": ..., "detail": <the SES event>}`, with an `id` that stays the same on a retry.

### Features

* **conditions:** take a Condition's day as a calendar date (ADR 0206) ([#2835](https://github.com/getsphericon/sphericon/issues/2835)) ([1ed941a](https://github.com/getsphericon/sphericon/commit/1ed941a1cc7e89df7046dde99bb3cd6ea905271a)), closes [#2157](https://github.com/getsphericon/sphericon/issues/2157)
* **console:** a Condition's value editors take their error from the form (ADR 0203) ([#2834](https://github.com/getsphericon/sphericon/issues/2834)) ([f4fc315](https://github.com/getsphericon/sphericon/commit/f4fc3158e577ee0ec9c950525d73da9aa69ae720))
* **console:** deleting a Sending domain says which DNS records to remove ([#2824](https://github.com/getsphericon/sphericon/issues/2824)) ([23487d4](https://github.com/getsphericon/sphericon/commit/23487d4139e758c23793349989c869427e4c8eef)), closes [#2810](https://github.com/getsphericon/sphericon/issues/2810)


### Bug Fixes

* **sending:** a Test send moves no deliverability rate ([#2818](https://github.com/getsphericon/sphericon/issues/2818)) ([f88d4fc](https://github.com/getsphericon/sphericon/commit/f88d4fc62192ebae487082e64f11418862bb0afa))
* **sending:** add the Integration's inbound columns to a database made before v0.15.0 ([f9efab2](https://github.com/getsphericon/sphericon/commit/f9efab2e02dbd0200d9d895289607b4010a8e500))
* **sending:** read SES event publishing as the EventBridge event it arrives in ([#2820](https://github.com/getsphericon/sphericon/issues/2820)) ([56d39bb](https://github.com/getsphericon/sphericon/commit/56d39bb8b51ebd9be41c3b222888edb7dad0d3b8))

## [0.15.0](https://github.com/getsphericon/sphericon/compare/v0.14.0...v0.15.0) (2026-12-15)


### ⚠ BREAKING CHANGES

* **sending:** the delivery webhook's `bounceKind` may be `sender`, a `generic` source's `hard: true` with a sender's code no longer suppresses, and a send SES refused from its own suppression list is `email.dropped`. Upgrade: handle `bounceKind: sender` in a webhook consumer as a fine address, and expect `email.dropped` for a send SES refused from its own suppression list. Past Events and Suppressions stay: to find addresses suppressed by a sender's code, list the `email.bounced` Events whose `statusCode` starts with `5.7.` and lift the Suppressions you choose by hand.
* **broadcasts:** Schedule of a Broadcast takes `schedule`, a union discriminated by `kind`, in place of `scheduledAt`, and a Broadcast answers `schedule` in place of `scheduledAt` on /api and MCP. Upgrade: run sphericon migrate; send `{"schedule": {"kind": "moment", "at": "<timestamp>"}}` to Schedule instead of `{"scheduledAt": "<timestamp>"}`, and read a Broadcast's `schedule` (an object with `kind`, or null) instead of `scheduledAt`.
* **schema:** oauth_refresh_tokens.client_id is dropped. It held no fact the grant's API token does not, so no data is lost. Upgrade: run sphericon migrate; the migration drops oauth_refresh_tokens.client_id, which held only a copy of the grant's client.
* **automations:** a Rule's `enroll_automation` Action is renamed `enroll` on /api, /site and MCP, and a Rule's Actions are a union discriminated by `type`. Upgrade: run sphericon migrate, which migrates the stored Rules; send `enroll` instead of `enroll_automation` in a Rule's Actions.
* **sending:** Presets are removed. SPHERICON_PRESETS_DIR, the sphericon preset commands, the Presets list endpoints and the presets_list MCP tool no longer exist; an Integration's preset and params are replaced by inbound. Upgrade: remove SPHERICON_PRESETS_DIR from the environment, and set each Integration's inbound adapter and its settings in the console or through inbound in the API.
* **export:** the Export streams, the `export:read` token scope and the `export` license feature are removed. Upgrade: stop reading /api/export/* and drop `export:read` from any API token; the migration drops the erasures and removals tables.

### Features

* **automations:** add the set field, enroll and notify steps and rule actions (ADR 0125) ([a2a564a](https://github.com/getsphericon/sphericon/commit/a2a564a368d0fb9a1038ab05bd8f9cc20482f1e8))
* **broadcasts:** schedule a Broadcast for a local time in each Recipient's zone (ADR 0157) ([057f5d9](https://github.com/getsphericon/sphericon/commit/057f5d96f4d57b60321e9bc925f00d754446ba54))
* compare a Split's paths with the first by an always-valid test (ADR 0192) ([#2752](https://github.com/getsphericon/sphericon/issues/2752)) ([b9128d8](https://github.com/getsphericon/sphericon/commit/b9128d852faf1324a330aca55eec7185ef97ab81))
* **console:** group the pickers of Event actions by channel, the custom events last ([#2747](https://github.com/getsphericon/sphericon/issues/2747)) ([1a0e3a0](https://github.com/getsphericon/sphericon/commit/1a0e3a0f51e52ae9d8cd42374eb6819a307f01df))
* **console:** show an Event source's connection status beside its platform ([411b956](https://github.com/getsphericon/sphericon/commit/411b9562ab70452580cab431bb5ab1a8ca15146c))
* **contacts:** the customer's server changes a Contact's email and phone, and its opt-outs follow (ADR 0265) ([#2799](https://github.com/getsphericon/sphericon/issues/2799)) ([844e6ab](https://github.com/getsphericon/sphericon/commit/844e6ab7cd66f9e18807e232c7ab9edd27e10761))
* **email:** a Test send and the Preview show the real mail (ADR 0256) ([#2728](https://github.com/getsphericon/sphericon/issues/2728)) ([bdeeeea](https://github.com/getsphericon/sphericon/commit/bdeeeea19bcd161ded4088b2deaf7fef1127a945))
* **export:** remove the Export streams and the exported-row rules ([#2741](https://github.com/getsphericon/sphericon/issues/2741)) ([e7ea9db](https://github.com/getsphericon/sphericon/commit/e7ea9db134e82c54f384fa48127bfd65448411b8))
* **instance:** count accepted non-Captured email in emails_sent_30d and show Unconfirmed in the Staff console ([#2782](https://github.com/getsphericon/sphericon/issues/2782)) ([cb2d44a](https://github.com/getsphericon/sphericon/commit/cb2d44af7fcf14c8331c3b1f8e0d01dd07079ce3)), closes [#2664](https://github.com/getsphericon/sphericon/issues/2664)
* **overview:** lead the Channels with revenue and each Channel's revenue per recipient (ADR 0262) ([#2753](https://github.com/getsphericon/sphericon/issues/2753)) ([a0e1f5b](https://github.com/getsphericon/sphericon/commit/a0e1f5bed76a2dfe521273ae647f951bca62bd2b))
* **overview:** show revenue per Channel in the Channels table, keep the scroll on a new period ([#2745](https://github.com/getsphericon/sphericon/issues/2745)) ([11993b3](https://github.com/getsphericon/sphericon/commit/11993b326dedddf728cc9d221879f8ed96518d21))
* **schema:** key the Enrollment's Firing, check the skipped entry's, drop the refresh token's client ([#2798](https://github.com/getsphericon/sphericon/issues/2798)) ([52706ec](https://github.com/getsphericon/sphericon/commit/52706ec0badbadbe5383a2e2bcdc9ca9a20188a1))
* **sending:** a Sender rejection is its own bounce and suppresses no one (ADR 0267) ([#2816](https://github.com/getsphericon/sphericon/issues/2816)) ([fbc8b0c](https://github.com/getsphericon/sphericon/commit/fbc8b0cd49e9a4280be9d6a2a042bc8af7d97b22))
* **sending:** read provider callbacks through Go Inbound adapters (ADR 0254) ([#2731](https://github.com/getsphericon/sphericon/issues/2731)) ([0959d1e](https://github.com/getsphericon/sphericon/commit/0959d1e0b08d0743ae115a6e1abdc8318eb8e28d))
* **telemetry:** count intake where it is written (ADR 0260) ([#2771](https://github.com/getsphericon/sphericon/issues/2771)) ([eaa42ca](https://github.com/getsphericon/sphericon/commit/eaa42ca9e5c5877e500ba80ea894b641cfe495bc))
* **ui:** put the status line on every page of a resource with a state ([#2750](https://github.com/getsphericon/sphericon/issues/2750)) ([6fc5bc7](https://github.com/getsphericon/sphericon/commit/6fc5bc73a4e4a2c037541d53b131e12fccc5d82f))
* **ui:** remove the header's Workspace search ([ed86758](https://github.com/getsphericon/sphericon/commit/ed8675860df095f362865d589ac9f150249cc6fe))
* **ui:** say what a resource does now on its status line, so its status never stands alone ([#2748](https://github.com/getsphericon/sphericon/issues/2748)) ([8ee58d6](https://github.com/getsphericon/sphericon/commit/8ee58d6ce1a80f064d0b3880f8a1760613910835))


### Bug Fixes

* **api:** word a refusal under its field by its reason alone ([#2770](https://github.com/getsphericon/sphericon/issues/2770)) ([3fde5d4](https://github.com/getsphericon/sphericon/commit/3fde5d4c624de105262cf3184df0a21ea6b2fcf5))
* **automations:** count an Automation's unsubscribes as attribution that survives an Erasure ([#2784](https://github.com/getsphericon/sphericon/issues/2784)) ([65c7635](https://github.com/getsphericon/sphericon/commit/65c7635d84c11e9d793503848ac2fc12f6c113e5)), closes [#2261](https://github.com/getsphericon/sphericon/issues/2261)
* **ci:** pr:wait ignores the jobs of a run that a newer run replaced ([#2817](https://github.com/getsphericon/sphericon/issues/2817)) ([ff4ac14](https://github.com/getsphericon/sphericon/commit/ff4ac14a71ddec5b3ef14befc330731e4d84df32))
* **console:** keep form rows aligned when a field shows an error ([#2755](https://github.com/getsphericon/sphericon/issues/2755)) ([80be22d](https://github.com/getsphericon/sphericon/commit/80be22d7c6f68e5e97ede7ff520456ceffad170f))
* **console:** keep the trigger events list private to its module ([3584694](https://github.com/getsphericon/sphericon/commit/358469444db9d3b70789e997fe738cf69617388e))
* **contacts:** a long attribute label or value wraps inside its cell ([5102fac](https://github.com/getsphericon/sphericon/commit/5102fac3459c8a52b112af73a8e19409ac7cd3e6))
* **overview:** index the rows the totals sum, which no longer copy per iteration ([54c88c9](https://github.com/getsphericon/sphericon/commit/54c88c9d1270be0d4a7bccc5d88887a800d3ab13))
* **overview:** show no count for a sending Broadcast without recipients yet ([d5d5b7a](https://github.com/getsphericon/sphericon/commit/d5d5b7a960a306f233938241b27bc17ffe6a3aaf))
* **overview:** show the Sends table's empty state when nothing was sent ([c593c22](https://github.com/getsphericon/sphericon/commit/c593c22f829630fac2a317b73234e3db351ac816))
* **release:** point the image's latest tag at the newest release after every build ([#2743](https://github.com/getsphericon/sphericon/issues/2743)) ([28e7e00](https://github.com/getsphericon/sphericon/commit/28e7e00c4589d3b89bf2288d92b164da011febaf))
* **test:** the export test of a deleted unused Tag commits its writes ([#2736](https://github.com/getsphericon/sphericon/issues/2736)) ([cc37ea1](https://github.com/getsphericon/sphericon/commit/cc37ea10bd230cb8c09c70169b237c999fa54229))
* **ticketcheck:** a hand-off to a closed spec keeps no ticket from an agent ([#2742](https://github.com/getsphericon/sphericon/issues/2742)) ([a25a22a](https://github.com/getsphericon/sphericon/commit/a25a22a77d8cd12741249966e9bf6a37acaa584d))
* **ui:** show the pointer over a clickable row and its name as plain text ([#2744](https://github.com/getsphericon/sphericon/issues/2744)) ([f71e271](https://github.com/getsphericon/sphericon/commit/f71e27185e8d30240333850f0d8e86e6abf89f0b))
* **ui:** space a wrapped control from its hint with Mantine's withBlockChildren ([#2751](https://github.com/getsphericon/sphericon/issues/2751)) ([fa7eaf9](https://github.com/getsphericon/sphericon/commit/fa7eaf985aa7391e572887ab4628166ca1ba5657))
* **ui:** the overview's Contacts card shows its figures in one row, without a chart ([#2746](https://github.com/getsphericon/sphericon/issues/2746)) ([4f41a4c](https://github.com/getsphericon/sphericon/commit/4f41a4c52daf880281394a4241ead7775fa01ae4))

## [0.14.0](https://github.com/getsphericon/sphericon/compare/v0.13.0...v0.14.0) (2026-12-14)


### ⚠ BREAKING CHANGES

* **export:** a cursor an Export stream issued before the transaction order is refused with `400`; every stream's cursor is a new token. Upgrade: Consumers restart each Export stream from no cursor (a full re-read) after upgrading, then keep the `X-Next-Cursor` it returns.
* **export:** the Outbound messages export stream no longer carries messages whose delivery state is `pending`; a message appears once it is sent, skipped, failed or unconfirmed. Upgrade: Make consumers of the `messages` export stream stop expecting `deliveryState` `pending`; a message they held as pending arrives again with its Outcome.

### Features

* **docs-links:** every Docs link a release shows comes from one registry ([1ec3cfc](https://github.com/getsphericon/sphericon/commit/1ec3cfc1f0d3d4d190f1c1fa8ea6b3397e09f4af))
* **email:** the author writes the email footer and the system supplies what it lacks ([#2715](https://github.com/getsphericon/sphericon/issues/2715)) ([2323224](https://github.com/getsphericon/sphericon/commit/23232241c8c9104b2ef0a9f858a63ef2b9ae16f9))
* **export:** a tracking refusal announces each Event it deletes as a Removal ([141f2a7](https://github.com/getsphericon/sphericon/commit/141f2a7a3e4fca5cfc9c482a3264b53531dde52c))
* **export:** an Export stream cursor of the updated_at order is refused ([4de9d7c](https://github.com/getsphericon/sphericon/commit/4de9d7c48b243f97a657a0c252fae7ccb81d849b))
* **export:** the migration and the writes outside a transaction stamp theirs (ADR 0251) ([82b5a64](https://github.com/getsphericon/sphericon/commit/82b5a64e3b4f117c23ea69877e4ca3d26dae94c5))
* **export:** the Outbound messages stream carries a message once it has an Outcome ([87b60d2](https://github.com/getsphericon/sphericon/commit/87b60d240bf9792542e948d228e5dd25557feac5))
* **messaging:** a Sending domain carries the default Reply-To, an Integration none ([#2721](https://github.com/getsphericon/sphericon/issues/2721)) ([ff17e49](https://github.com/getsphericon/sphericon/commit/ff17e490ac629eb30071196fa09ae11609ef2dbd))
* **orders:** refuse a repeated order fact that changes its lines ([#2681](https://github.com/getsphericon/sphericon/issues/2681)) ([a637af6](https://github.com/getsphericon/sphericon/commit/a637af628e20e0ff36b70b6e15684080a652942d))
* **pr-wait:** report every red check at once, retry gh, and say what is red on main ([#2713](https://github.com/getsphericon/sphericon/issues/2713)) ([66890fe](https://github.com/getsphericon/sphericon/commit/66890fe1dd3b9143073ee0f288c0033351f6524e))
* **pr-wait:** summarise golangci-lint, ast-grep and i18next-cli findings in the failure report ([#2726](https://github.com/getsphericon/sphericon/issues/2726)) ([bb0a1cc](https://github.com/getsphericon/sphericon/commit/bb0a1cc21735fbe6a625d157e5bea6aa544679eb))
* **templates:** discard a deleted Template and keep it on its messages (ADR 0246) ([5331f68](https://github.com/getsphericon/sphericon/commit/5331f683c10f97c83a361283bd296706015ca4af))
* the database holds one message per logical send and owner-consistent references ([#2680](https://github.com/getsphericon/sphericon/issues/2680)) ([fd054da](https://github.com/getsphericon/sphericon/commit/fd054daa6c2c20a24b8a498efa780dfbff71188d))
* **tracking:** an Identify keeps its traits, and a server-only Event source declares Custom fields ([#2712](https://github.com/getsphericon/sphericon/issues/2712)) ([02a6960](https://github.com/getsphericon/sphericon/commit/02a6960939f8e4efaee3724bfa32343c0086dd8c))
* visitor identification attaches the visitor's orders to the contact ([#2682](https://github.com/getsphericon/sphericon/issues/2682)) ([447df5d](https://github.com/getsphericon/sphericon/commit/447df5d172c5c2eb63e4c6c417080f3ceb679dd4))


### Bug Fixes

* **api:** declare the template.discard audit action, hide export_removals from MCP ([7c9f3cc](https://github.com/getsphericon/sphericon/commit/7c9f3cc362cfba4e09bffeec4ceaf4b06d035697))
* **db:** add written_xid without a table rewrite ([deb722f](https://github.com/getsphericon/sphericon/commit/deb722fe41413955163c20225e161b538a96562a))
* **erasure:** a message found by address alone loses the Enrollment too ([58c8374](https://github.com/getsphericon/sphericon/commit/58c837431863392306b30ef94c5b9cdd59731bc3))
* **erasure:** no foreign key changes an exported message or Event column (ADR 0246) ([4a6e78f](https://github.com/getsphericon/sphericon/commit/4a6e78f43da412d506f9d55195fd097dc43057f7))
* **export:** stamp a bulk create with the one transaction that writes it ([1d95e65](https://github.com/getsphericon/sphericon/commit/1d95e656b1e8010aacdcd5276f5695f0af412f6a))
* **export:** the horizon is this database's running transactions, not the cluster's ([f1bad7e](https://github.com/getsphericon/sphericon/commit/f1bad7e2fd9c4e33c6fa05e135c97022de5f845e))
* **fixtures:** the InboxFirst Owner is Ines again ([#2669](https://github.com/getsphericon/sphericon/issues/2669)) ([3ec5648](https://github.com/getsphericon/sphericon/commit/3ec564870f99265358c471a86d46ad45893b0764))
* green main after the footer change: lint, hold tests, e2e footer address ([#2729](https://github.com/getsphericon/sphericon/issues/2729)) ([c421221](https://github.com/getsphericon/sphericon/commit/c4212217604f496dd0cba9013df58327074c017d))
* **i18n:** regenerate resource types for template.discard ([8d010bd](https://github.com/getsphericon/sphericon/commit/8d010bd63f0083b2fb6af1db06cfca8f53ea43cd))
* **lint:** godoc, tag removal behind the contacts module, test write reasons ([9a83445](https://github.com/getsphericon/sphericon/commit/9a83445fe8222b1aac5d64fdc1babaf1db1dafdf))
* **migrations:** add the restrict foreign keys NOT VALID and validate them after ([8468839](https://github.com/getsphericon/sphericon/commit/8468839c74df057ca780d181e267ee802868af74))
* **outbound:** give every Outbound message its own channel ([#2727](https://github.com/getsphericon/sphericon/issues/2727)) ([df649c7](https://github.com/getsphericon/sphericon/commit/df649c718234289e887fbf186ad24b4ac84e1987))
* **tags:** deleting a Tag re-delivers the Contacts that carried it (ADR 0246) ([d1579d7](https://github.com/getsphericon/sphericon/commit/d1579d79def66a6a1e0dee6b93ec5479493f4adb))
* **tasks:** close three task gaps in generate:ent, test:mutation and test:e2e ([#2720](https://github.com/getsphericon/sphericon/issues/2720)) ([982dbde](https://github.com/getsphericon/sphericon/commit/982dbde4ef97cb993f4ad5592f42a027a7698e5f))
* **tickets:** frontier starts only ready-for-agent sub-issues ([#2714](https://github.com/getsphericon/sphericon/issues/2714)) ([364974c](https://github.com/getsphericon/sphericon/commit/364974c7029be290a42d69521abed669cdc8c2c4))
* **ui:** every grid's row opens by a click anywhere on it again ([#2723](https://github.com/getsphericon/sphericon/issues/2723)) ([83b12eb](https://github.com/getsphericon/sphericon/commit/83b12ebd2e3162f275cf9a76aaf3b4f990bfdc88))
* **ui:** table toolbar actions take the grid's own button style ([#2722](https://github.com/getsphericon/sphericon/issues/2722)) ([afa0b1a](https://github.com/getsphericon/sphericon/commit/afa0b1aaef03658898274233847080e47665e4c4))

## [0.13.0](https://github.com/getsphericon/sphericon/compare/v0.12.0...v0.13.0) (2026-12-14)


### ⚠ BREAKING CHANGES

* **sending:** the delivery state of a Message in the external and site contracts gains `unconfirmed`, and the Broadcast, Automation, analytics and mailbox-provider reports gain an `unconfirmed` count. Upgrade: Make clients of `/api` and `/site` accept the delivery state `unconfirmed`; run `sphericon migrate`, which adds the claim's attempt, lease end and hand-over columns and the key row's generation.
* **db:** The database schema now starts at Major 6. Upgrade: Back up the previous database and install on a new database. For a disposable development database, run `mise run db:reset`.

### Features

* a Rule's Publish review refuses what Publish would, at the field (ADR 0203) ([#2600](https://github.com/getsphericon/sphericon/issues/2600)) ([fb04f89](https://github.com/getsphericon/sphericon/commit/fb04f897d5230b9bf87a9b8144bf21b6c08f23d0)), closes [#2090](https://github.com/getsphericon/sphericon/issues/2090)
* an email address is a typed value in its Email case, its domain in ASCII (ADR 0244) ([#2592](https://github.com/getsphericon/sphericon/issues/2592)) ([4b5b652](https://github.com/getsphericon/sphericon/commit/4b5b652df1f8032c96c5039e7a8137e05a0a6ba1))
* **console:** split the tracking settings into Site tracker, Identity and Event sources ([#2643](https://github.com/getsphericon/sphericon/issues/2643)) ([f22be6a](https://github.com/getsphericon/sphericon/commit/f22be6a483f80c5a5c88d87125511fcc9f255658))
* **contacts:** a Custom field test is two-valued and typed by the field ([#2670](https://github.com/getsphericon/sphericon/issues/2670)) ([961b5ee](https://github.com/getsphericon/sphericon/commit/961b5eefb4e9e3658c04a839069af779d78a0e18))
* inputs outside a form become small schema forms (ADR 0203) ([#2601](https://github.com/getsphericon/sphericon/issues/2601)) ([0c7e1e5](https://github.com/getsphericon/sphericon/commit/0c7e1e5e42795e2cec2eb4ee643f2f839dd1db85))
* message editors take their error from the form (ADR 0203) ([#2589](https://github.com/getsphericon/sphericon/issues/2589)) ([83b84e9](https://github.com/getsphericon/sphericon/commit/83b84e9e8d6264b430158455b398a0dff74266f6))
* **sdks:** generate the Node SDK's TypeDoc reference ([d7a91ee](https://github.com/getsphericon/sphericon/commit/d7a91ee9c48413fa497aa1e04833dca6e9a933ee))
* **sending:** a send goes out at most once, and Usage counts what a provider accepted ([#2639](https://github.com/getsphericon/sphericon/issues/2639)) ([2f6c0da](https://github.com/getsphericon/sphericon/commit/2f6c0da036ca3a9c7ac8b98088085824ac095f37))
* **settings:** link each platform's webhook guide and quiet the Connect button ([de4f62f](https://github.com/getsphericon/sphericon/commit/de4f62fccfdf94ca13b8ce61e8fbac3c057ba2fb))
* **ticketcheck:** check a spec or a ticket from its draft, before it is published ([#2602](https://github.com/getsphericon/sphericon/issues/2602)) ([904d613](https://github.com/getsphericon/sphericon/commit/904d61355b62ee051a4cfb99e09b7575e4ed9b36)), closes [#1767](https://github.com/getsphericon/sphericon/issues/1767)


### Bug Fixes

* a CSV import starts with the mapping it read in its start transaction ([#2641](https://github.com/getsphericon/sphericon/issues/2641)) ([2213c19](https://github.com/getsphericon/sphericon/commit/2213c19b230ee02cb44be64c9929c4112fa580f5)), closes [#2632](https://github.com/getsphericon/sphericon/issues/2632)
* **account:** give every account page the same width ([#2642](https://github.com/getsphericon/sphericon/issues/2642)) ([12601e0](https://github.com/getsphericon/sphericon/commit/12601e06586dd315f5d69492e3d273bcbdc34591))
* **app:** the app's Close keeps to its budget, a failed New frees its listener ([#2605](https://github.com/getsphericon/sphericon/issues/2605)) ([a5d31a7](https://github.com/getsphericon/sphericon/commit/a5d31a77593b96d3b1cdbbdf1ad8f251152d02eb))
* **app:** the app's Close keeps to its budget, a failed New frees its listener, and an unread migration status is logged ([a5d31a7](https://github.com/getsphericon/sphericon/commit/a5d31a77593b96d3b1cdbbdf1ad8f251152d02eb))
* **bounds:** the email address bound is checked by internal/kernel/emailaddress ([#2651](https://github.com/getsphericon/sphericon/issues/2651)) ([b7561bd](https://github.com/getsphericon/sphericon/commit/b7561bd099df58602d49e69b52b1239d56e99d03))
* **console:** link the SDKs to their pages on the documentation site ([e4d1771](https://github.com/getsphericon/sphericon/commit/e4d1771014887f3a17b0281bf970f012e33a6b0a))
* **jobs:** refresh the Private Relay ranges one at a time ([#2649](https://github.com/getsphericon/sphericon/issues/2649)) ([f01de20](https://github.com/getsphericon/sphericon/commit/f01de2054faabf89dfc07012dd74fee9055d9a00))
* **mise:** each build of custom-gcl lints on a cache of its own ([#2597](https://github.com/getsphericon/sphericon/issues/2597)) ([662a3b7](https://github.com/getsphericon/sphericon/commit/662a3b770eb6cf699f8fae88a9f13e8dfb345284))
* **orders:** restate an Order once per drained batch and read revenue from one snapshot ([#2668](https://github.com/getsphericon/sphericon/issues/2668)) ([c4700db](https://github.com/getsphericon/sphericon/commit/c4700db48464cb4f7bc55a2022add0269bdddc3e)), closes [#2636](https://github.com/getsphericon/sphericon/issues/2636)
* the stored email address bound is owned by emailaddress ([#2646](https://github.com/getsphericon/sphericon/issues/2646)) ([c2c180c](https://github.com/getsphericon/sphericon/commit/c2c180c5ab653e2c105f1e290947fef8f50cb6cd))
* **ui:** destructive actions are not red, as in Cloudscape ([35d3f47](https://github.com/getsphericon/sphericon/commit/35d3f4739459dd91672b3f845a313525184add8f))


### Performance Improvements

* **mise:** run generate's Go generators and the rest side by side ([#2590](https://github.com/getsphericon/sphericon/issues/2590)) ([2e940c1](https://github.com/getsphericon/sphericon/commit/2e940c1439e2051d728897c458d368cc587973ee))
* **mise:** run moq with goverter's GOEXPERIMENT so it reuses goverter's compile ([#2579](https://github.com/getsphericon/sphericon/issues/2579)) ([f3ea40f](https://github.com/getsphericon/sphericon/commit/f3ea40fedb0bf42b49913fca3e0422718033a97f))


### Miscellaneous Chores

* **db:** collapse the application migrations into one baseline again ([#2582](https://github.com/getsphericon/sphericon/issues/2582)) ([378b929](https://github.com/getsphericon/sphericon/commit/378b929d61c3f7869a18c82c8f7dd4e4ec009d66))

## [0.12.0](https://github.com/getsphericon/sphericon/compare/v0.11.0...v0.12.0) (2026-12-13)


### ⚠ BREAKING CHANGES

* /api, /site and /staff and the SDKs rename a resource's state fields: an Enrollment's status to progressState (and its list filter), a Broadcast's status to sendState (and the site list filter), a Message's status to deliveryState (MessageDeliveryState), the message export row's status to deliveryState, a Tracking domain's role, state and stateChangedAt to rotationState, servingState and servingStateChangedAt, a Staff invitation's deliveryStatus to deliveryState, and a Contact import's state to progressState, with their enum types. Upgrade: read and filter by the new field names wherever a client read status, state, role or deliveryStatus of these resources, and stateChangedAt of a Tracking domain; a consumer of the messages export stream reads deliveryState. The migration renames the columns in place and keeps their data.
* **automations:** the Automation and Rule resources of /api and /site, and the SDKs, name their status activityState (enums AutomationActivityState and RuleActivityState), and the audit log records Publish, Deactivate and Revert as automation.publish, automation.deactivate, automation.revert, rule.publish, rule.deactivate and rule.revert instead of an update. The migration keeps no Automation or Rule of an earlier release. Upgrade: read activityState where a client read status, and match the new audit actions; reset a database that holds Automations or Rules (`mise run db:reset`) before it migrates.
* sign-up is closed by default on a selfhosted Instance that already has a User. Upgrade: open sign-up in the Staff console (Instance, Sign-up) if the Instance should keep taking new sign-ups; Invitations and `sphericon user create-owner` work whatever the switch.
* the contact.erased webhook and the Erasures stream replace visitorIds with visitors. Upgrade: read visitors[].visitorId and visitors[].namespace instead of visitorIds.
* require on an Integration's create what an update may leave blank (ADR 0234) ([#2465](https://github.com/getsphericon/sphericon/issues/2465))

### Features

* a Condition tests a Contact's Orders, and an order Event's Rules run after the Order (ADRs 0162, 0235) ([#2492](https://github.com/getsphericon/sphericon/issues/2492)) ([c9b5236](https://github.com/getsphericon/sphericon/commit/c9b5236de03d0dc16f7db02e41385a2ea8905f53))
* a machine's field is named after the state it tracks ([#2574](https://github.com/getsphericon/sphericon/issues/2574)) ([65b5487](https://github.com/getsphericon/sphericon/commit/65b54877808406d6ea4a57af7b8eb112054648c0))
* a visitor id is shown and erased with its namespace on every public surface (ADR 0236) ([#2502](https://github.com/getsphericon/sphericon/issues/2502)) ([9e2eb9f](https://github.com/getsphericon/sphericon/commit/9e2eb9f9028f5e8602e11a82569711ce95527a84))
* an Event source for customer data platforms: Segment and RudderStack (ADR 0236) ([#2484](https://github.com/getsphericon/sphericon/issues/2484)) ([01cc9f7](https://github.com/getsphericon/sphericon/commit/01cc9f770d7350a311fbc0aec3c1ba24b1d248dc))
* **automations:** a version carries its live or draft state instead of its owner pointing at it ([#2552](https://github.com/getsphericon/sphericon/issues/2552)) ([660fad4](https://github.com/getsphericon/sphericon/commit/660fad4f2197327be416c17e45903fc4f3e1c029))
* **console:** one way to load lists, submit forms and preview messages (ADR 0228) ([#2460](https://github.com/getsphericon/sphericon/issues/2460)) ([6d9b5c5](https://github.com/getsphericon/sphericon/commit/6d9b5c593b1820c15a02470f2fe46277cc80a013))
* require on an Integration's create what an update may leave blank (ADR 0234) ([#2465](https://github.com/getsphericon/sphericon/issues/2465)) ([58ff025](https://github.com/getsphericon/sphericon/commit/58ff02500348c02c73b6259a29827baf492dc5fe))
* sign-up follows the Mode; Turnstile guards sign-up, resend and password recovery (ADR 0237) ([#2500](https://github.com/getsphericon/sphericon/issues/2500)) ([e6975ef](https://github.com/getsphericon/sphericon/commit/e6975efece1177a2de679467a823866f04f74ac6))
* start a send only from a verified Sending domain (ADR 0233) ([#2463](https://github.com/getsphericon/sphericon/issues/2463)) ([daa911e](https://github.com/getsphericon/sphericon/commit/daa911e8a5fa71bdadbf26bf40cb31548de354e7))


### Bug Fixes

* **analyzers:** count the Event source intake among the HTTP handlers ([#2520](https://github.com/getsphericon/sphericon/issues/2520)) ([39ebda5](https://github.com/getsphericon/sphericon/commit/39ebda5ae902ca2cd47ae3be0e187cc51a620a42))
* **api:** hold an Idempotency-Key whatever the case of the Bearer scheme ([dca5664](https://github.com/getsphericon/sphericon/commit/dca56640e33f135c4b005c22bd0efc860e4bd965))
* **api:** refuse an id outside the EntityId pattern with a 400 ([#2494](https://github.com/getsphericon/sphericon/issues/2494)) ([aa73ef4](https://github.com/getsphericon/sphericon/commit/aa73ef41276ddbce580c762a93b7e0e636d980a1))
* **contenthosts:** treat a name with an empty label as no host ([7573113](https://github.com/getsphericon/sphericon/commit/75731138af0554e32cb1f6b7395bc5e092e9a751))
* **deps:** move minimatch 11 to a fixed release and record why 10 stands ([003678c](https://github.com/getsphericon/sphericon/commit/003678c1e8ab165d510d521ec0fa4e62867367cb))
* **deps:** move to Go 1.27.5 for GO-2026-7052 ([#2535](https://github.com/getsphericon/sphericon/issues/2535)) ([a946fa3](https://github.com/getsphericon/sphericon/commit/a946fa3794f72b5695d349dc0d3feb0bedef1d5b))
* **deps:** patch react-dom with React's fix for a deleted hidden Activity ([#2536](https://github.com/getsphericon/sphericon/issues/2536)) ([e0f5ca5](https://github.com/getsphericon/sphericon/commit/e0f5ca50bbd93af3808ccc3b9f731c2bbcdf9b5c))
* **docker:** copy the pnpm patches before the install ([8efef0a](https://github.com/getsphericon/sphericon/commit/8efef0a992c6de141dcd8c9c6ef51be7990a804b))
* get the nightly contract and coverage runs green ([#2525](https://github.com/getsphericon/sphericon/issues/2525)) ([889cced](https://github.com/getsphericon/sphericon/commit/889cced9f3a3c16e523e36f13a0b121c6e81873f))
* review follow-ups of the backend architecture review ([#2461](https://github.com/getsphericon/sphericon/issues/2461)) ([df1371f](https://github.com/getsphericon/sphericon/commit/df1371f1e54d976fdbd7da604e6a874e7eaf8782))
* **tags:** match Tag names across Unicode forms and case folds ([#2532](https://github.com/getsphericon/sphericon/issues/2532)) ([8dfadbd](https://github.com/getsphericon/sphericon/commit/8dfadbdf29d60f640b15f3363d23b97f0a3cc681))
* **tasks:** keep check:osv's script free of a Tera comment opener ([49b5d97](https://github.com/getsphericon/sphericon/commit/49b5d97aa2487c949841478c433b765e82029532))

## [0.11.0](https://github.com/getsphericon/sphericon/compare/v0.10.0...v0.11.0) (2026-12-11)


### ⚠ BREAKING CHANGES

* a Contact an earlier build created from a User keeps its subject_id as an ordinary alias and loses its link to the User. Upgrade: none; run the migrations.
* **api:** the external API is served under /api, not /api/v1, and the contract's servers name no version in the path. A request to /api/v1 is a 404. Upgrade: run `sphericon migrate` as usual; it adds api_version to api tokens and webhook endpoints with the current version as the default. Point API clients at /api (the edge rewrites /* to /api/*, so https://api.sphericon.app/v1 becomes https://api.sphericon.app) and update the SDKs.
* **api:** the external API moved to versioned /api/v1 paths. Updates are PATCH requests that take If-Match, lists are cursor pages, errors carry new problem codes and statuses (a bad request is 400), broadcasts are one /broadcasts resource, events are one POST /events, erasure and export address the contact in the body, writes take an Idempotency-Key, and responses carry RateLimit headers. A client written against the old paths and shapes must be updated. Upgrade: run `sphericon migrate` as usual; the migration drops outbound_messages.request_digest and adds the idempotency keys table. Update API clients and SDKs to the new /api/v1 contract.
* **config:** the DO_NOT_TRACK environment variable has been renamed.

### Features

* **account:** switch the second factor on and off and show codes in its modal ([#2393](https://github.com/getsphericon/sphericon/issues/2393)) ([5d6343c](https://github.com/getsphericon/sphericon/commit/5d6343c40e5f9fd5fcf8a6b53a9a8a98eb177ccf))
* **api:** the external API follows HTTP's standards, then Stripe's practice ([#2348](https://github.com/getsphericon/sphericon/issues/2348)) ([5e06d4c](https://github.com/getsphericon/sphericon/commit/5e06d4c690b2cd4db2f3bc6d5b577f81d6791d9c))
* **api:** the external API's version travels in a Sphericon-Version header pinned per credential ([#2446](https://github.com/getsphericon/sphericon/issues/2446)) ([c327253](https://github.com/getsphericon/sphericon/commit/c327253615c25001296f9181ec9d67d6c009a8c1))
* **auth:** count a minute down on every resend-verification button ([#2354](https://github.com/getsphericon/sphericon/issues/2354)) ([7deae0b](https://github.com/getsphericon/sphericon/commit/7deae0beb56ce3f1f2631773973f03de4c22cb98))
* **auth:** show verification mail waits and recover failed sends ([#2369](https://github.com/getsphericon/sphericon/issues/2369)) ([a645b19](https://github.com/getsphericon/sphericon/commit/a645b194f6398cb61bd8dfb16d92754ec83bbb97))
* collect Instance activity in a Staff-selected Workspace ([#2386](https://github.com/getsphericon/sphericon/issues/2386)) ([ce21a24](https://github.com/getsphericon/sphericon/commit/ce21a24982ecb9d887af9b25d7426731259e1e0b))
* **console:** add Staff account settings ([1937cad](https://github.com/getsphericon/sphericon/commit/1937cad0687c3f7f2d1ab3f398a2a4c9b220e46d))
* **console:** organize workspace details in tabs ([9c88e62](https://github.com/getsphericon/sphericon/commit/9c88e623e8fe2aa161a76eb854f44e23765f9771))
* **integrations:** an Integration may take no events, and a generic source declares what it sends ([#2442](https://github.com/getsphericon/sphericon/issues/2442)) ([48ffdf0](https://github.com/getsphericon/sphericon/commit/48ffdf005e1c8479034847fe882718028b64f658))
* simplify the Workspace setup checklist ([#2389](https://github.com/getsphericon/sphericon/issues/2389)) ([8b34a08](https://github.com/getsphericon/sphericon/commit/8b34a08bc01e6fded2b4b77a6b12e06c18c7ed21))
* **staff:** delegate permissions and invite Staff ([#2388](https://github.com/getsphericon/sphericon/issues/2388)) ([feee9e1](https://github.com/getsphericon/sphericon/commit/feee9e1851ab38e4018bd9062ddbc0d7a5171f80))
* **staff:** manage Staff access by resource and action ([feee9e1](https://github.com/getsphericon/sphericon/commit/feee9e1851ab38e4018bd9062ddbc0d7a5171f80))
* **telemetry:** trace database queries, outbound calls, and recovered panics ([#2370](https://github.com/getsphericon/sphericon/issues/2370)) ([059636f](https://github.com/getsphericon/sphericon/commit/059636fc9ec2909c6e457fa5513cac1212ea4156))
* **ui:** stack the toasts instead of listing them ([db85ef5](https://github.com/getsphericon/sphericon/commit/db85ef5ac65f0ed89d82b810d82723a314a194a9))


### Bug Fixes

* **auth:** clarify the sign-up survey and its answers ([aca55a0](https://github.com/getsphericon/sphericon/commit/aca55a0fa8bedfbd1aad3dec34860716a48da956))
* **auth:** explain why email verification asks for a password ([b404ac6](https://github.com/getsphericon/sphericon/commit/b404ac640e58cd6da9dd8799e0cc6807288c24ba))
* **auth:** keep email verification and password reset steps across page loads ([#2371](https://github.com/getsphericon/sphericon/issues/2371)) ([e23dd99](https://github.com/getsphericon/sphericon/commit/e23dd99fecda96d1a4e9dfa69cc720ac4e1d2c0e))
* bring main's CI back to green after the external API change ([#2445](https://github.com/getsphericon/sphericon/issues/2445)) ([094e31b](https://github.com/getsphericon/sphericon/commit/094e31b7452c1428acd4245afe81f9094598531b))
* **config:** use SPHERICON_DO_NOT_TRACK for telemetry and release checks ([#2391](https://github.com/getsphericon/sphericon/issues/2391)) ([e6a3337](https://github.com/getsphericon/sphericon/commit/e6a33371c70bf966596d84661ae3abec62e00b9e))
* **console:** add workspace row actions ([16ce39e](https://github.com/getsphericon/sphericon/commit/16ce39e18cac1319400ecf1004cc0c2d83711b17))
* **console:** autocomplete the Instance activity workspace ([#2392](https://github.com/getsphericon/sphericon/issues/2392)) ([6c6f7ee](https://github.com/getsphericon/sphericon/commit/6c6f7ee4cf97395654d63da96f08c6c0db39d949))
* **console:** derive the job queue link from the server route ([701ea53](https://github.com/getsphericon/sphericon/commit/701ea539624a37899b51a7a268a3184be9e6c225))
* **console:** hide the verification code label ([9ad0456](https://github.com/getsphericon/sphericon/commit/9ad045645b91d62985857cd16136b66f379c50df))
* **console:** improve two-step verification ([5d0347e](https://github.com/getsphericon/sphericon/commit/5d0347ebdb9e204e563f544b9bbbb9e5ced545a8))
* **console:** move job queue to the sidebar footer ([6e2afa6](https://github.com/getsphericon/sphericon/commit/6e2afa64f9c7124e2c1fe87c9ce89f4dcdb04eba))
* **console:** regenerate links for Staff account settings ([3c38de3](https://github.com/getsphericon/sphericon/commit/3c38de3bf8f274c35e3786774bcfece23e576b78))
* **console:** show workspace creation date last ([058abee](https://github.com/getsphericon/sphericon/commit/058abeef3f85fcbf59686f58053e21d033d325cf))
* **dev:** mark Air builds as development on release tags ([6b48b1a](https://github.com/getsphericon/sphericon/commit/6b48b1ac6b1e67ee1ef42295af661365930c2f2e))
* **devtools:** restore the combined TanStack panel ([5677787](https://github.com/getsphericon/sphericon/commit/56777878bb313ac34166570eef769bf76e03df5d))
* **settings:** drop the Domains note from Email, inline the link on Tracking ([521c830](https://github.com/getsphericon/sphericon/commit/521c830d8603aec61e4d564f5f118901dde34056))
* **staff:** streamline authenticator code verification ([#2390](https://github.com/getsphericon/sphericon/issues/2390)) ([3ed0fc3](https://github.com/getsphericon/sphericon/commit/3ed0fc3a83868fe3b74c1d27dc995bd2bb852346))
* **ui:** drop the doubled divider in the user menu without a workspace ([3e2b2a9](https://github.com/getsphericon/sphericon/commit/3e2b2a9d9f53491c7f55f53c2d3156ddab1aec0c))
* **ui:** drop the header's search on the settings pages ([c407abd](https://github.com/getsphericon/sphericon/commit/c407abdfa74585d94f227e864ac2fdd6200d37cb))
* **ui:** explain a disabled setting and a note on one control with an inline hint ([33e7797](https://github.com/getsphericon/sphericon/commit/33e77977de11258799a82c198bc146351857cd6d))
* **ui:** put a field's description under its input ([0fc2b82](https://github.com/getsphericon/sphericon/commit/0fc2b829ac55b22099294415ba5d95483f74d9a3))
* validate console fields when they lose focus ([#2355](https://github.com/getsphericon/sphericon/issues/2355)) ([161c03c](https://github.com/getsphericon/sphericon/commit/161c03c80ca24abc8d4502d9612e34f89fd7d2a2))
* **web:** keep fieldNameOf private to apiErrors ([d2b083d](https://github.com/getsphericon/sphericon/commit/d2b083dddaa57e9ec0b0e00f46c2a51741112c42))


### Code Refactoring

* architecture review follow-ups of the backend (ADR 0229, 0230, 0231) ([#2448](https://github.com/getsphericon/sphericon/issues/2448)) ([474608a](https://github.com/getsphericon/sphericon/commit/474608a979e5be2d36c8081cfa480cba7077d78b))

## [0.10.0](https://github.com/getsphericon/sphericon/compare/v0.9.0...v0.10.0) (2026-12-09)


### ⚠ BREAKING CHANGES

* **db:** The database schema now starts at Major 5. Upgrade: Back up the previous database and install on a new database. For a disposable development database, run `mise run db:reset`.
* **orders:** Order movements require a currency. Financial history holds their identities. Upgrade: Recreate a populated development database with mise run db:reset.
* **email:** email_lint (POST /emails/lint) takes `doc` as BlockNote's array of blocks with optional `previewText` and `style`; email_schema (GET /emails/schema) returns `document`, `style`, `rules` and `example` instead of `editorVersion`, `nodes` and `marks`; the lint codes `off_brand_color` and `off_brand_font` are gone. Upgrade: nothing to run; a client builds its document from the JSON Schema email_schema returns and drops any handling of the two lint codes.
* **settings:** on /api and in the MCP tools, an author's `kind` and an Audit log entry's credential `kind` read `agent_connection` where they read `connection`, and the audit export's `credential_kind` too. Upgrade: an /api client reads `agent_connection` for what an agent's token wrote.
* **consent:** POST /site/workspaces/{workspaceId}/contacts/{contactId}/opt-outs answers 204 with no body. POST /site/workspaces/{workspaceId}/contact-exports takes the Contacts list's filter as query parameters (email, tag, country, emailState, smsState, telegramState, emailOptedOutOf, emailOptedOutOfAutomationId); the body's `filter` and SiteContactsFilterInput are removed. The consent read adds `automations`, `broadcasts` and each Channel's `optedOutBy`. Upgrade: nothing to do.
* **consent:** the `sms` and `telegram` condition leaves are removed; use `channelState`.
* **email:** an email document (`doc`) written through the API or MCP holds its blocks inside the editor's container, {"type":"doc","content":[{"type":"container","content":[...]}]}; a document without it is refused with a 422 that says so. Upgrade: nothing to run; a client that writes `doc` puts its blocks inside the container node. Messages already stored keep sending as they are.
* SPHERICON_EVENTS_RETENTION is removed and no Event is deleted by age. Upgrade: unset SPHERICON_EVENTS_RETENTION; nothing replaces it.
* **email:** write every email as the editor's document (ADR 0216) ([#2259](https://github.com/getsphericon/sphericon/issues/2259))
* **ui:** the site and staff APIs no longer return `qrCode` on a TOTP enrollment; a client draws the QR code from `otpauthUri` (site) or `uri` (staff). Upgrade: nothing to do on the Instance; an API client that showed `qrCode` draws the QR code from `otpauthUri` or `uri`.
* **api:** on /api, an Event Trigger's `cooldown` (seconds) is `cooldownHours` (whole hours), and `enrollmentKey`, a send Step's `integrationId`, an email Step's `doc` and a Telegram Step's `unsubscribeButton` and `imageUrl` are always present: `''` or `null` for none. An HTTP Step reads `url` and `secret` blank and each header with a blank `value`. Upgrade: an /api client sends and reads an Event Trigger's cooldown as `cooldownHours`, and reads `''` or `null` where a field used to be absent.
* **site:** on /api, a Channel's first Integration becomes its default whatever `isDefault` says (a Test inbox only when asked), and a create with a blank `name` is no longer refused: the Integration is named after where it sends from (its host, region or endpoint, bot or sender). Upgrade: an /api client that creates a Channel's first Integration with `isDefault: false` makes another Integration the default afterwards if it needs one; a client that relied on the refusal of a blank name checks the name before it sends.
* **broadcasts:** sending or scheduling a Broadcast past draft and scheduled, and unscheduling one that is not scheduled, answer 409 instead of 422. Upgrade: nothing to do on the Instance; an API client that matched 422 for these refusals matches 409.
* **lifecycle:** resetting the Second factor of a member who has none and no Passkey answers 409 instead of 422. Upgrade: nothing to do on the Instance; an API client that matched 422 for this refusal matches 409.
* **lifecycle:** Publish of a Rule or an Automation with neither draft nor live version, and Revert of one with no draft above a live version, answer 409 instead of 422. Upgrade: nothing to do on the Instance; an API client that matched 422 for these two refusals matches 409.
* **api:** an /api client reads the bracketed paths in a problem's `errors` (`entries[1].name`, was `entries.1.name`).
* **automations:** Step and path ids are uuid columns, and a request with a Step id that is not a UUID is a 400 from the decoder instead of a 422 naming the Step.
* **broadcasts:** a null segmentId no longer means all contacts. On create segmentId is optional and, left out, leaves the draft with no audience; Send and Schedule refuse it with 422 until an update or a change of its segment names one. The change of a segment requires an id, and the outside-window count requires a condition. Upgrade: to send to everyone, create a segment with no conditions and name it on the broadcast. A draft that went to all contacts asks for its segment again; a scheduled one fails at its plan, so unschedule it and name its segment first.

### Features

* a new legal document version asks nothing of existing users ([#2077](https://github.com/getsphericon/sphericon/issues/2077)) ([7e0b54c](https://github.com/getsphericon/sphericon/commit/7e0b54cde9c7891d2f0103e2b784505f690b5214))
* **analytics:** workspace analytics per Channel (ADR 0211) ([#2217](https://github.com/getsphericon/sphericon/issues/2217)) ([29c9856](https://github.com/getsphericon/sphericon/commit/29c985662cad959e232c730a3c17b6705d55c7c8))
* **api:** bracket an index in a problem's field paths ([#2108](https://github.com/getsphericon/sphericon/issues/2108)) ([bedb592](https://github.com/getsphericon/sphericon/commit/bedb5924b841a6d46682675a37ff724cf9b3ad91))
* **api:** say on the Workspace whether the Two-factor requirement withholds it ([#2076](https://github.com/getsphericon/sphericon/issues/2076)) ([394cdcd](https://github.com/getsphericon/sphericon/commit/394cdcd0d1e25b0fcb3328fb348826181c2cd1a0))
* **api:** take an Automation's steps and Trigger as the console holds them ([#2152](https://github.com/getsphericon/sphericon/issues/2152)) ([26f1c7b](https://github.com/getsphericon/sphericon/commit/26f1c7b676661168c846bb5d1f1f16416160510a))
* **attention:** make Needs attention a page of its own (ADR 0209) ([#2194](https://github.com/getsphericon/sphericon/issues/2194)) ([746befd](https://github.com/getsphericon/sphericon/commit/746befd7ef8a06e4c79919593ff0970bfa3bb0a3))
* **automations:** lay the automation report out as the Broadcast report ([#2225](https://github.com/getsphericon/sphericon/issues/2225)) ([06c0f33](https://github.com/getsphericon/sphericon/commit/06c0f337333018942d7459eb845502adf7a8d6b1))
* **broadcasts:** a Broadcast's pages and contract per Channel (ADR 0210) ([#2205](https://github.com/getsphericon/sphericon/issues/2205)) ([543f09c](https://github.com/getsphericon/sphericon/commit/543f09cd724646e22c220fc7c242782dd41293ca))
* **broadcasts:** choose a broadcast's segment in its editor ([#2067](https://github.com/getsphericon/sphericon/issues/2067)) ([90c3d2b](https://github.com/getsphericon/sphericon/commit/90c3d2b5a041dd55a6a2709463682c96a8f65c80))
* **broadcasts:** create from a modal and edit as a checklist ([#2065](https://github.com/getsphericon/sphericon/issues/2065)) ([186fe8c](https://github.com/getsphericon/sphericon/commit/186fe8c5b5c2be52019c2231e626b311b56a0678))
* **broadcasts:** drop the Opened column from the broadcast list ([a5175e9](https://github.com/getsphericon/sphericon/commit/a5175e9aa1c8e4e87ef01128ca6ffc05550dbbda))
* **broadcasts:** edit the /site Broadcast as it is ([#2096](https://github.com/getsphericon/sphericon/issues/2096)) ([127f826](https://github.com/getsphericon/sphericon/commit/127f82688b390ba38d096cc102a2ab30eb9e3b66))
* **broadcasts:** preview what a broadcast sends from its report, Edit a draft from there ([#2178](https://github.com/getsphericon/sphericon/issues/2178)) ([f95d395](https://github.com/getsphericon/sphericon/commit/f95d3959ff81751a67b854eb91ef5bfb73c1c718))
* **conditions:** make the Condition builder easier to read ([#2204](https://github.com/getsphericon/sphericon/issues/2204)) ([e9ff2dd](https://github.com/getsphericon/sphericon/commit/e9ff2ddad959f9e17dd7e939edf4609b7c38edf0))
* **consent:** a Contact's consent on every Channel, one Channel state, and who opted out of what ([#2245](https://github.com/getsphericon/sphericon/issues/2245)) ([bfbdcc2](https://github.com/getsphericon/sphericon/commit/bfbdcc26d7f783f9c1d56b0ecb644ac55b621192))
* **contacts:** edit the /site Contact as it is ([#2098](https://github.com/getsphericon/sphericon/issues/2098)) ([191fbee](https://github.com/getsphericon/sphericon/commit/191fbee5360ab4bfc17fd0523b8dc2393687b875))
* **dev:** open the log and daemon panes when dev runs in Rex ([#2285](https://github.com/getsphericon/sphericon/issues/2285)) ([47b67c4](https://github.com/getsphericon/sphericon/commit/47b67c403b385eeac565d9f936afbb3d37fd70ce))
* **editor:** show the Inspector beside the message editor ([#2068](https://github.com/getsphericon/sphericon/issues/2068)) ([b6709e9](https://github.com/getsphericon/sphericon/commit/b6709e9840decc115b9b9ba30c89177d18271a14))
* **email:** write an email in BlockNote and render it in Go (ADR 0218) ([#2280](https://github.com/getsphericon/sphericon/issues/2280)) ([56d4aaf](https://github.com/getsphericon/sphericon/commit/56d4aafa096d1118c59a975314d80ba831cb5e40))
* **email:** write every email as the editor's document (ADR 0216) ([#2259](https://github.com/getsphericon/sphericon/issues/2259)) ([aa612e7](https://github.com/getsphericon/sphericon/commit/aa612e76cdf1a8c1a8abf368b64bd74ddd78a88c))
* facts are never deleted by age (ADR 0215) ([#2258](https://github.com/getsphericon/sphericon/issues/2258)) ([51725a2](https://github.com/getsphericon/sphericon/commit/51725a26b226a329866e78be34670c5b268f2472))
* **fixtures:** add SMS and Telegram scenarios to Brightpath ([#2219](https://github.com/getsphericon/sphericon/issues/2219)) ([9fcb4dc](https://github.com/getsphericon/sphericon/commit/9fcb4dccb4c415aeea102415e0f2ccd0d3dedd5c))
* **header:** center a page search, move the switcher right and Needs attention to the sidebar's foot ([cbff7b0](https://github.com/getsphericon/sphericon/commit/cbff7b01f41ff04492a04b4cee54a3afb52e2dd5))
* images in email, uploaded to a Workspace's image library ([#2188](https://github.com/getsphericon/sphericon/issues/2188)) ([fa4b3cd](https://github.com/getsphericon/sphericon/commit/fa4b3cdcfefd61f2f5ab1498c1e495137bb13a57))
* **navbar:** rework the sidebar on Mantine 10's navigation ([#2283](https://github.com/getsphericon/sphericon/issues/2283)) ([b6308d1](https://github.com/getsphericon/sphericon/commit/b6308d1406f135190da517660f33b71b113ae18b))
* revenue per recipient on Broadcast and Automation reports ([#2008](https://github.com/getsphericon/sphericon/issues/2008)) ([c3284e5](https://github.com/getsphericon/sphericon/commit/c3284e567ee69f79b53ad726ab55fae896b46e67))
* **rules:** filter run history by event and recorded action ([#2312](https://github.com/getsphericon/sphericon/issues/2312)) ([cb66513](https://github.com/getsphericon/sphericon/commit/cb66513c5e9c0d0ac09ead60c10ca891e626bbf9))
* **sdk:** add Go, Java, C#, Python, PHP and Ruby clients for the external API ([#2350](https://github.com/getsphericon/sphericon/issues/2350)) ([4758978](https://github.com/getsphericon/sphericon/commit/475897860f070ea0f1cc3bde2a7ac38b36161a52))
* **sdk:** document the SDKs and generate the browser SDK's TypeDoc reference ([#2349](https://github.com/getsphericon/sphericon/issues/2349)) ([69a4e53](https://github.com/getsphericon/sphericon/commit/69a4e53e93c731fbb40b59ffac017e62d70f4b5e))
* **server:** measure every request at the edge with otelhttp ([#2101](https://github.com/getsphericon/sphericon/issues/2101)) ([8762c1e](https://github.com/getsphericon/sphericon/commit/8762c1ec990d04b366298f64aeb5094f5a2b9d3b))
* **settings:** a flat settings sidebar, a Domains page and the Agent connection (ADR 0220) ([#2300](https://github.com/getsphericon/sphericon/issues/2300)) ([3735472](https://github.com/getsphericon/sphericon/commit/373547297a242a843773e11f082eb97e238aa237))
* **settings:** group channel pages in the sidebar ([#2315](https://github.com/getsphericon/sphericon/issues/2315)) ([ed65b3e](https://github.com/getsphericon/sphericon/commit/ed65b3ebdee13eaf12baf682c647d4660711973b))
* **settings:** link tracking to every SDK guide ([#2352](https://github.com/getsphericon/sphericon/issues/2352)) ([d18a177](https://github.com/getsphericon/sphericon/commit/d18a177199f31047b2500895744293537905cdc3))
* **settings:** move the access policies to a Security page ([#2294](https://github.com/getsphericon/sphericon/issues/2294)) ([4694492](https://github.com/getsphericon/sphericon/commit/4694492d5212fabe0760e25dd107a8749bbb6484))
* **settings:** show each Workspace setting as its value and edit it in a modal ([#2278](https://github.com/getsphericon/sphericon/issues/2278)) ([6c24373](https://github.com/getsphericon/sphericon/commit/6c243730f816026c398e7fa71279d8c1aff2e4c3))
* **site:** an update takes the resource as read and ignores its revision ([#2117](https://github.com/getsphericon/sphericon/issues/2117)) ([be1366b](https://github.com/getsphericon/sphericon/commit/be1366b2dda5a707c9ebb5d54452641c1b8c91af))
* **site:** let a console write name no revision ([#2111](https://github.com/getsphericon/sphericon/issues/2111)) ([d9ebd02](https://github.com/getsphericon/sphericon/commit/d9ebd02d0d61695a842628f45edfe9d38d5144a6))
* **site:** move the contact import mapping to TanStack Form and take it as the form holds it ([#2149](https://github.com/getsphericon/sphericon/issues/2149)) ([946b733](https://github.com/getsphericon/sphericon/commit/946b73389de5f4d55dea8a74e5db8c836862e2d1))
* **site:** move the Integrations forms to TanStack Form and take an Integration as read ([#2150](https://github.com/getsphericon/sphericon/issues/2150)) ([10622b7](https://github.com/getsphericon/sphericon/commit/10622b7515f2db41c0346e259270706439a09c00))
* **site:** move the Sending rules form to TanStack Form and read Sending windows by the day of the week ([#2147](https://github.com/getsphericon/sphericon/issues/2147)) ([49026dc](https://github.com/getsphericon/sphericon/commit/49026dca50b8770b20e76d163f04715769bddbaa))
* **site:** move the Template and Brand kit forms to TanStack Form and take their values as they are ([#2137](https://github.com/getsphericon/sphericon/issues/2137)) ([7c3a555](https://github.com/getsphericon/sphericon/commit/7c3a5559d826953114a140a8670c9bc636d8fc86))
* **site:** move the Workspace settings forms to TanStack Form and take their values as they are ([#2145](https://github.com/getsphericon/sphericon/issues/2145)) ([2b5c242](https://github.com/getsphericon/sphericon/commit/2b5c242c37d45fededf1ba087642996f2eb395b0))
* **tracking:** highlight the setup snippets, with a copy button inside each block ([#2293](https://github.com/getsphericon/sphericon/issues/2293)) ([541bd32](https://github.com/getsphericon/sphericon/commit/541bd32bd5c140fd87d5368965b8eb543596c5d6))
* **ui:** add a block handle, column outlines and an expand control to the message editor ([#2221](https://github.com/getsphericon/sphericon/issues/2221)) ([0979280](https://github.com/getsphericon/sphericon/commit/0979280b18ae4a43cea1d26446a86eff4992f7fa))
* **ui:** add search and filters to table refresh toolbars ([10f0d97](https://github.com/getsphericon/sphericon/commit/10f0d977d6df5e7a35cb40a85b9fe707f4ac8340))
* **ui:** align automation report navigation with broadcasts ([#2218](https://github.com/getsphericon/sphericon/issues/2218)) ([51d42da](https://github.com/getsphericon/sphericon/commit/51d42daea9cdb51d4434240ba5956941344ac79b))
* **ui:** archived and lifted rows are a data grid toggle filter ([6e57870](https://github.com/getsphericon/sphericon/commit/6e57870de24429f72fed2333793bbcb067732913))
* **ui:** audit log rows open their details, and modal rows open by keyboard ([#2260](https://github.com/getsphericon/sphericon/issues/2260)) ([4302093](https://github.com/getsphericon/sphericon/commit/4302093fea0bce3ad9453d6eebb2eede3a6d9d00))
* **ui:** bind every paged list's filters to the data grid ([#2287](https://github.com/getsphericon/sphericon/issues/2287)) ([8fec403](https://github.com/getsphericon/sphericon/commit/8fec403fb593ee1207e684581451d2855657550b))
* **ui:** compact broadcast controls and illustrate the Brightpath draft ([eff399a](https://github.com/getsphericon/sphericon/commit/eff399a783c3b4c2745f81460e9d2d8e1b547a40))
* **ui:** every table row opens something, declared by the table ([#2257](https://github.com/getsphericon/sphericon/issues/2257)) ([dc319d4](https://github.com/getsphericon/sphericon/commit/dc319d457064be8b85dcdc5a2d8d2b29b87aba37))
* **ui:** expand one needs attention item at a time ([#2220](https://github.com/getsphericon/sphericon/issues/2220)) ([4e7b7a6](https://github.com/getsphericon/sphericon/commit/4e7b7a6eda965d966968057dcb82a10c2016e91f))
* **ui:** expand the email editor and support full screen writing ([7622365](https://github.com/getsphericon/sphericon/commit/76223658a5636c8115eafe06b4dfbde03d91205c))
* **ui:** filter the scopes in the token create dialogs ([#2320](https://github.com/getsphericon/sphericon/issues/2320)) ([14dbfe5](https://github.com/getsphericon/sphericon/commit/14dbfe52a816284e210e8bf459dbef8bef0b705c))
* **ui:** give the SMS and Telegram editors a row of actions over the text, as email's ([cdf9889](https://github.com/getsphericon/sphericon/commit/cdf9889f5d13ac83710e06853c15f076d32ee65c))
* **ui:** move to Mantine 10 and take its colors as they are ([#2279](https://github.com/getsphericon/sphericon/issues/2279)) ([8550297](https://github.com/getsphericon/sphericon/commit/8550297b1abc0ee4757da58422a9348d9ede1e72))
* **ui:** one Preview for SMS and Telegram, and a Telegram editor laid out as its message ([72e6e77](https://github.com/getsphericon/sphericon/commit/72e6e770edcb2ef2ae6584ce46f4431a688a71b4))
* **ui:** put Broadcasts, Automations and Rules on top of the navigation ([ab16afd](https://github.com/getsphericon/sphericon/commit/ab16afd4c5858765293d6fdb70a8c8d8c2292734))
* **ui:** say a Segment's Condition in a line on its page ([9b42154](https://github.com/getsphericon/sphericon/commit/9b4215447a739cba3b5f086a936a6965e625938c))
* **ui:** say what each Segment's Condition tests in the Segments list ([6398138](https://github.com/getsphericon/sphericon/commit/6398138c627f9c2388344ac5d82b5acf0a155a1a))
* **ui:** say what every resource is after its name in the page header ([#2224](https://github.com/getsphericon/sphericon/issues/2224)) ([972b3e7](https://github.com/getsphericon/sphericon/commit/972b3e7bb8c6c46e02a4af309fddb8cd59555cc7))
* **ui:** settings as a Mantine DataList, the workspace name edited in place ([#2288](https://github.com/getsphericon/sphericon/issues/2288)) ([0004b8e](https://github.com/getsphericon/sphericon/commit/0004b8e11e54622cba46e6ed01d1c49e34a4f931))
* **ui:** show a Contact's Channel states as icons in one Channels column ([858168d](https://github.com/getsphericon/sphericon/commit/858168d9b6075d6606edcd2c764b799cb5ad8c7a))
* **ui:** show a pending Join domain's record as fields to copy ([#2266](https://github.com/getsphericon/sphericon/issues/2266)) ([680fb44](https://github.com/getsphericon/sphericon/commit/680fb44609a44dfa28f53f748c693833782dd355))
* **ui:** show a Segment's contacts as the Contacts list does ([b7fa71f](https://github.com/getsphericon/sphericon/commit/b7fa71f57e27b6697e620a1e9de93ddd0f8fc9a7))
* **ui:** show a Tracking domain's records as fields to copy ([#2268](https://github.com/getsphericon/sphericon/issues/2268)) ([7099fcf](https://github.com/getsphericon/sphericon/commit/7099fcf8449328a3076d63d6940a684446799a6d))
* **ui:** show each Segment's authors and when it changed in the Segments list ([136a9cc](https://github.com/getsphericon/sphericon/commit/136a9cc401a11b9e956745f4cc927c5c6b7bfca7))
* **ui:** show every Event action's code in a table's action column ([#2256](https://github.com/getsphericon/sphericon/issues/2256)) ([4b7787a](https://github.com/getsphericon/sphericon/commit/4b7787a86b3ade9b72c731e7863a1d42d9ec7cc2))
* **ui:** the overview's sends as one table, an attention alert and a Contacts card ([#2227](https://github.com/getsphericon/sphericon/issues/2227)) ([734ae19](https://github.com/getsphericon/sphericon/commit/734ae1934dd87e146c5a0f23525a0396d4b1259a))
* **ui:** use Mantine 9.9's DownloadTrigger, QRCode, Persona, PhoneInput and scroll fades ([#2244](https://github.com/getsphericon/sphericon/issues/2244)) ([c6f7aeb](https://github.com/getsphericon/sphericon/commit/c6f7aeb49eca131b782ddebc0bfe3302ea1d10f2))
* **ui:** write a Telegram message in a formatting editor, its image uploaded into it ([66dfc1f](https://github.com/getsphericon/sphericon/commit/66dfc1f53cefa967e67d5bcaeb70ce1fb9e3e8b4))
* **ui:** write SMS and Telegram messages in a column as narrow as a message ([66fb51c](https://github.com/getsphericon/sphericon/commit/66fb51c8affc0ad3d2ea6050ed16da0906afd944))
* **web:** move the Broadcast pages to TanStack Form and schedule on the Workspace's clock ([#2141](https://github.com/getsphericon/sphericon/issues/2141)) ([080e176](https://github.com/getsphericon/sphericon/commit/080e17689b76553d5809e8065f98900cfda4acbc))


### Bug Fixes

* **analytics:** show recent activity in the grid on quiet days ([6b40ccf](https://github.com/getsphericon/sphericon/commit/6b40ccfe332ee1aeaa4ed205c6f7f1bd54491b9c))
* **analytics:** size recent activity columns to their contents ([5d4249b](https://github.com/getsphericon/sphericon/commit/5d4249b6552ace977b67117d4fc3bfca91b40d13))
* **automations:** drop the methodology footnote under the report's figures ([0931d30](https://github.com/getsphericon/sphericon/commit/0931d303ef28a2f3c9fb9cf68d8b48363ff3a46b))
* **automations:** say how the report's delivery figures count, next to opens and clicks ([#2262](https://github.com/getsphericon/sphericon/issues/2262)) ([196cab0](https://github.com/getsphericon/sphericon/commit/196cab0283769e6afacdead3adc53fd903c1c9e1))
* **broadcasts:** name the edit page's link to the report Report, not View ([f97e0e2](https://github.com/getsphericon/sphericon/commit/f97e0e2bc7159c340a3a41a5e4c4764363aaf0e5))
* **broadcasts:** put the test send back in the editor's action row, behind a button ([#2190](https://github.com/getsphericon/sphericon/issues/2190)) ([599a871](https://github.com/getsphericon/sphericon/commit/599a871b7ddbb4dbe15b6b93fd427f0871ff4b7d))
* center the remove action button beside rule inputs ([f130a93](https://github.com/getsphericon/sphericon/commit/f130a935ae991c12b9361556254767059da0d0aa))
* **checks:** a line opts out of check:copies when its number only equals a limit ([#2286](https://github.com/getsphericon/sphericon/issues/2286)) ([d7f815c](https://github.com/getsphericon/sphericon/commit/d7f815cec42744c20445b0e96805d484cc0a5f36))
* **conditions:** keep the Condition builder's branch lines whole ([2e894b6](https://github.com/getsphericon/sphericon/commit/2e894b6b04dfc470aacb6ba474c6131d90b08b95))
* **consent:** an unblock that lifts a Telegram opt-out records telegram.resubscribed ([#2228](https://github.com/getsphericon/sphericon/issues/2228)) ([793d8e3](https://github.com/getsphericon/sphericon/commit/793d8e359a08186ee7f359b3baac03a90802e2dc))
* **console:** publish a rule or an automation at the revision its review was read on ([#2163](https://github.com/getsphericon/sphericon/issues/2163)) ([9a51a72](https://github.com/getsphericon/sphericon/commit/9a51a72acafe0d9cd062dd8a3a08724ea7c0411e))
* **csvfile:** read back a guarded cell that began with CRLF ([#2070](https://github.com/getsphericon/sphericon/issues/2070)) ([6aa9870](https://github.com/getsphericon/sphericon/commit/6aa98703930589bbdbbd3470d15ea256d7ab3883))
* **dev:** keep worktree DNS ports above the shared Postgres port ([#2345](https://github.com/getsphericon/sphericon/issues/2345)) ([3278790](https://github.com/getsphericon/sphericon/commit/3278790f5fc809ec28464a715329e4ce6c73907d))
* **dev:** let a linked worktree's dev server see its own edits ([#2071](https://github.com/getsphericon/sphericon/issues/2071)) ([666b1f9](https://github.com/getsphericon/sphericon/commit/666b1f97fccb563ea4cfc4c8924dc32aee5c7095))
* **dev:** the dev database drops with live sessions, and the dev notes say how to sign in ([#2269](https://github.com/getsphericon/sphericon/issues/2269)) ([bde57b1](https://github.com/getsphericon/sphericon/commit/bde57b17c855d8de154c4e720014b51438541f21))
* **devtools:** keep the tracking domain form responsive ([#2347](https://github.com/getsphericon/sphericon/issues/2347)) ([92a2040](https://github.com/getsphericon/sphericon/commit/92a204093b5d3a3662ac03d5006b53a4e5938e5f))
* **editor:** center the block handle beside its block ([1580c80](https://github.com/getsphericon/sphericon/commit/1580c80d100457ec05a32e3906863e5ab5c6317f))
* **editor:** supply the utility classes and input reset the Inspector expects ([#2222](https://github.com/getsphericon/sphericon/issues/2222)) ([ccbc483](https://github.com/getsphericon/sphericon/commit/ccbc483ec8c9b113efd8dbff0ba79b60b8c2244e))
* **email:** write every email document with the editor's container (ADR 0217) ([#2263](https://github.com/getsphericon/sphericon/issues/2263)) ([838d5ae](https://github.com/getsphericon/sphericon/commit/838d5ae9b71e37cb668f768f9cef994ceafdf729))
* **forms:** leaving an unchanged field no longer moves Save from under the press ([#2303](https://github.com/getsphericon/sphericon/issues/2303)) ([f2e6cc1](https://github.com/getsphericon/sphericon/commit/f2e6cc131b3de1b5ad44af38179487033820329a))
* **forms:** show a refusal no field renders under the nearest field above it ([#2177](https://github.com/getsphericon/sphericon/issues/2177)) ([b51e8f1](https://github.com/getsphericon/sphericon/commit/b51e8f1b2c67af44e038ce158a01367731ea0ace))
* **forms:** show a refusal under every field the form renders ([#2166](https://github.com/getsphericon/sphericon/issues/2166)) ([2c1db1e](https://github.com/getsphericon/sphericon/commit/2c1db1e216121e8f0dce3a0a898bd37d0c42eb5a))
* **helm:** run one replica by default, so the chart starts with no storage set ([#2223](https://github.com/getsphericon/sphericon/issues/2223)) ([9be41e9](https://github.com/getsphericon/sphericon/commit/9be41e99285103c3255726cbb24f2534429cbdc5))
* **integrations:** take an Inbound Save's refusal of the params away once they change ([#2174](https://github.com/getsphericon/sphericon/issues/2174)) ([669eb1f](https://github.com/getsphericon/sphericon/commit/669eb1f64d581a5f4e26c1b33e0625847f75c5e2))
* keep no hidden empty state under a table's rows, and tighten the frontend tests ([#2115](https://github.com/getsphericon/sphericon/issues/2115)) ([04c0445](https://github.com/getsphericon/sphericon/commit/04c0445eee796baec5f6fb7d79f6d903b40fe89b))
* **live-events:** name a System event action as the Activity feed does ([6f28ba5](https://github.com/getsphericon/sphericon/commit/6f28ba530868c484038c985ec577cbbd21e09503))
* **live-events:** show a payload in the JSON viewer, its top level open ([18a2460](https://github.com/getsphericon/sphericon/commit/18a2460a14b15f9a5c403333696b82bd4c99b430))
* **mcpserver:** refuse a result that is not its JSON and read the Bearer scheme in any case ([#2103](https://github.com/getsphericon/sphericon/issues/2103)) ([0082e43](https://github.com/getsphericon/sphericon/commit/0082e43fa1916de3b2a08264a3734662de903e55))
* **orders:** restate revenue from accepted financial facts ([#2313](https://github.com/getsphericon/sphericon/issues/2313)) ([5b7f26a](https://github.com/getsphericon/sphericon/commit/5b7f26ae6a6ad08d0339af8d69f6a52f16d112ba))
* **segments:** space the Condition builder from its hint ([1633156](https://github.com/getsphericon/sphericon/commit/163315634748bdca68e3f65766240ba5cc93dfbd))
* **settings:** explain provider warnings on hover and focus ([ac330d7](https://github.com/getsphericon/sphericon/commit/ac330d7fb4970950490ba9a62b19c2eef098486f))
* **settings:** fit domain names and align domain actions ([9a9e71b](https://github.com/getsphericon/sphericon/commit/9a9e71be78f3de3aa8fce129859302f0dc3a6570))
* **settings:** let the danger zone's descriptions run the page's width ([76260ad](https://github.com/getsphericon/sphericon/commit/76260ad2819b59beb239b18d41d916917f23c8fe))
* **settings:** put a page's first collection's Add in the page header ([#2296](https://github.com/getsphericon/sphericon/issues/2296)) ([90bd5a2](https://github.com/getsphericon/sphericon/commit/90bd5a22443d2e0c82ff062f4a7c972e56a38af6))
* **settings:** show channel warnings on the affected provider ([#2318](https://github.com/getsphericon/sphericon/issues/2318)) ([5e36d67](https://github.com/getsphericon/sphericon/commit/5e36d670d3dbdc15ec74ddfe673ca7fa4022df80))
* **settings:** show the sending rules' caps and windows as two settings, their hours in the regional format ([#2290](https://github.com/getsphericon/sphericon/issues/2290)) ([69bf35a](https://github.com/getsphericon/sphericon/commit/69bf35a255f24796cc5fc741ded061d0f7d4f251))
* **settings:** size the confirmation email label to its text ([ae9643f](https://github.com/getsphericon/sphericon/commit/ae9643fb28496094e3bbe93141596e85498f7772))
* **suppressions:** confirm a lift in the default color, not red ([4b86e92](https://github.com/getsphericon/sphericon/commit/4b86e928c615d4b5c5fecf8ae5d9054098c0b5a4))
* **suppressions:** keep the add form's height when its Channel changes ([33c095a](https://github.com/getsphericon/sphericon/commit/33c095ab085d1c2fc56b2a5f5f1e8dcb9866ca98))
* **suppressions:** show each suppression's Channel in the list ([3cb193b](https://github.com/getsphericon/sphericon/commit/3cb193b03dd87f1de36712db3cfd4e996b008c4d))
* **ui:** align email warnings to the left of the editor toolbar ([76b0377](https://github.com/getsphericon/sphericon/commit/76b037775094257bf8d0a7db94536f9b1f200398))
* **ui:** align rule form description spacing ([0dea8cc](https://github.com/getsphericon/sphericon/commit/0dea8ccf022b8905c62f59be5d1294a92e8ad467))
* **ui:** ask for the keys, the name and the tags when a Contact is created ([b7af73c](https://github.com/getsphericon/sphericon/commit/b7af73c5b05ccc6352abe673b86a05b19e5f315f))
* **ui:** center a setting's pencil on the value's first line ([c90d35b](https://github.com/getsphericon/sphericon/commit/c90d35b49a612730ebfaff37815abe808da694ad))
* **ui:** confirm an action wherever the opposite action does not undo it ([#2208](https://github.com/getsphericon/sphericon/issues/2208)) ([5ef5776](https://github.com/getsphericon/sphericon/commit/5ef5776709898d990fbf4b092c173874796301aa))
* **ui:** drop the borders around the overview's blocks ([23cc1b4](https://github.com/getsphericon/sphericon/commit/23cc1b49ec7161d206130daa91c39442a0f72c80))
* **ui:** edit the workspace name in a modal like every other setting ([c3a4256](https://github.com/getsphericon/sphericon/commit/c3a4256d6e165dc6b4c6657d525e50e68219aaa1))
* **ui:** end an email editor's actions with Preview, its Expand an icon before it ([5a37b21](https://github.com/getsphericon/sphericon/commit/5a37b213ec3d77cceceeb505a2c84d88469d50fd))
* **ui:** expand the email editor within the browser tab ([ed7a363](https://github.com/getsphericon/sphericon/commit/ed7a363295769cecad470ac88a7e5c9e5ceb838e))
* **ui:** fit captured message columns and label standalone action menus ([#2306](https://github.com/getsphericon/sphericon/issues/2306)) ([fe8454f](https://github.com/getsphericon/sphericon/commit/fe8454fc72400e81c655a07ef0f24d7adb690812))
* **ui:** fit email previews to their content ([6d9ed63](https://github.com/getsphericon/sphericon/commit/6d9ed6340349c3edd14ab66a818c931879aaaa19))
* **ui:** give the Segment, Broadcast and Webhook pages the actions of their rows ([#2322](https://github.com/getsphericon/sphericon/issues/2322)) ([01cdb86](https://github.com/getsphericon/sphericon/commit/01cdb86ec1f09dd02c60b0c003e72e73341c3f74))
* **ui:** keep a Rule's Publish in the header on its edit page too ([ba7d718](https://github.com/getsphericon/sphericon/commit/ba7d718f2cc7d831b49a76810dc5aee160089e2c))
* **ui:** keep a wide image of a Telegram message inside its editor ([ce08bbe](https://github.com/getsphericon/sphericon/commit/ce08bbe37c682fbfe51ddeb9a08f6c164dd65ed4))
* **ui:** keep red for the confirmations of destructive actions ([8d7d10d](https://github.com/getsphericon/sphericon/commit/8d7d10d9e06b3dcca63c8f0819a2ff267d576698))
* **ui:** keep the Copy button whole beside a long one-time secret ([#2302](https://github.com/getsphericon/sphericon/issues/2302)) ([f652274](https://github.com/getsphericon/sphericon/commit/f652274dfa6f290fe3d0edffe35a0bfd324776ef))
* **ui:** keep the link identity tokens label on one line ([f72f922](https://github.com/getsphericon/sphericon/commit/f72f9225ee66df5a0a77861829c6975eae295bbc))
* **ui:** keep the overview's header tight and its Channels table in the page ([a34b22f](https://github.com/getsphericon/sphericon/commit/a34b22fc722104640a207f4f196d0100f148b994))
* **ui:** keep the personal token create button visible in short windows ([86e33b8](https://github.com/getsphericon/sphericon/commit/86e33b8a42ee756f4c953536602ce5200e0865d7))
* **ui:** label the workspace id in the switcher ([b58305c](https://github.com/getsphericon/sphericon/commit/b58305c906fb09970d4708180926d413bbe307cc))
* **ui:** larger headings and wider gaps between the overview's sections ([10803fc](https://github.com/getsphericon/sphericon/commit/10803fce4e0944b96cd1e502ce3c2523778518b7))
* **ui:** limit line length for settings descriptions ([#2314](https://github.com/getsphericon/sphericon/issues/2314)) ([0338a92](https://github.com/getsphericon/sphericon/commit/0338a92e8c72f4a7fce4a3a17fb24aa6fceaaa6b))
* **ui:** line a Telegram message's settings up with the top of its text ([888e0e1](https://github.com/getsphericon/sphericon/commit/888e0e1ee1af1cb1c37938b3952c5b3c40220b58))
* **ui:** match join domain verify button size to tracking domains ([34838ce](https://github.com/getsphericon/sphericon/commit/34838ce023ab549bc095780850289d1e2e58ba89))
* **ui:** move a Rule's Deactivate into its resource actions menu ([27c6b1e](https://github.com/getsphericon/sphericon/commit/27c6b1e3012b2fa0efb5599ad231600b3215d7a1))
* **ui:** name every action of a table's column at one size ([9393e49](https://github.com/getsphericon/sphericon/commit/9393e49a0183cb8dbf7a32f014c617448f01b399))
* **ui:** name the figure cards and the tracking hosts, and find canvas nodes by what they say ([#2131](https://github.com/getsphericon/sphericon/issues/2131)) ([e37770b](https://github.com/getsphericon/sphericon/commit/e37770b33a6718c65c822ecc5d883c641d3798a1))
* **ui:** name the period once above the overview's Channels table ([c9921b0](https://github.com/getsphericon/sphericon/commit/c9921b08f0aae9e701dfdba779ea6d4def1213e0))
* **ui:** name the repeated controls of the builders, the canvas and the import ([#2121](https://github.com/getsphericon/sphericon/issues/2121)) ([410e63b](https://github.com/getsphericon/sphericon/commit/410e63b89b4649e84cd7bb4857df4e02e3834211))
* **ui:** outline the email editing area ([fcf3411](https://github.com/getsphericon/sphericon/commit/fcf3411496f8449df93ddfe993753e0d40478a8e))
* **ui:** place content warnings beside the email preview ([b3ec2ec](https://github.com/getsphericon/sphericon/commit/b3ec2ec1fcbfac1eb44e1d7e1879872fd4cf2237))
* **ui:** place table refresh actions inside their grids ([cddda61](https://github.com/getsphericon/sphericon/commit/cddda61504fa00f218ac593c58b7ba944346076f))
* **ui:** put a Rule editor's actions in one row at its end ([fbdd2a7](https://github.com/getsphericon/sphericon/commit/fbdd2a7153259b9e8582f935514eb08a15f2a2a3))
* **ui:** put a Rule's Delete in its page's resource actions menu ([fa7a811](https://github.com/getsphericon/sphericon/commit/fa7a8112de78528603d51448131fedf4f71f0630))
* **ui:** put the audit log's filters in its grid toolbar and fit its columns ([#2295](https://github.com/getsphericon/sphericon/issues/2295)) ([dc177bf](https://github.com/getsphericon/sphericon/commit/dc177bf805bd38f97013403cd8eb9f276829fc87))
* **ui:** put the copy button of a DNS record inside its value ([450ae2b](https://github.com/getsphericon/sphericon/commit/450ae2b0240b40ee1a7b6040d07cf9e48bc369ff))
* **ui:** resource page menus: accessible chevron, Publish's reason, an Automation's actions ([#2321](https://github.com/getsphericon/sphericon/issues/2321)) ([aa331ad](https://github.com/getsphericon/sphericon/commit/aa331ad50ff83ddd45f355c178b6a3b8d562cdbc))
* **ui:** show a Rule's actions menu as a compact chevron beside Edit ([62027c6](https://github.com/getsphericon/sphericon/commit/62027c6bc40bb7fac367e12ec653ecbcd25483eb))
* **ui:** show email broadcast warnings on demand in the header ([65947a3](https://github.com/getsphericon/sphericon/commit/65947a36842055d02f4d63c226267445f1669041))
* **ui:** show single-field settings titles once ([1ccc8c1](https://github.com/getsphericon/sphericon/commit/1ccc8c1e5effd8df6ae34d5f01a08be123f01313))
* **ui:** show the hover of a quiet button on a gray panel and on white ([52a5601](https://github.com/getsphericon/sphericon/commit/52a56015918c51c86ab5b66835896aa023015019))
* **ui:** show the overview's attention alert as a yellow outline ([d27e027](https://github.com/getsphericon/sphericon/commit/d27e027e8a2a2fb333a5b62cbb1609d1f72a8e22))
* **ui:** shrink headings on a narrow screen again, as Bootstrap's RFS does ([f776d35](https://github.com/getsphericon/sphericon/commit/f776d35c541227d30680ac503f68135544cfa270))
* **ui:** size data grid columns to their contents by default ([e4e1bdf](https://github.com/getsphericon/sphericon/commit/e4e1bdf1689b5bb89e36887388871a301cbfbff2))
* **ui:** space a Telegram message's settings apart and put Add a button by its caption ([6a032ec](https://github.com/getsphericon/sphericon/commit/6a032ec3f453d5c229dfe80b1882cca27cd4fbdd))
* **ui:** stand a Telegram message's settings at the bottom of its text, divided ([ec1bf88](https://github.com/getsphericon/sphericon/commit/ec1bf88a80e619aa5dbe287116e426c7e07eb056))
* **ui:** use Mantine calendars for activity and broadcast scheduling ([f944f03](https://github.com/getsphericon/sphericon/commit/f944f03a9e674623b1dfc7e26e92d72ba7c8003d))


### Performance Improvements

* **mcpserver:** build the MCP server at its first request ([#2081](https://github.com/getsphericon/sphericon/issues/2081)) ([d18f258](https://github.com/getsphericon/sphericon/commit/d18f2583832365cf117baa5f53b1ad0726acbc6e))


### Miscellaneous Chores

* **db:** collapse application migrations into one baseline ([#2351](https://github.com/getsphericon/sphericon/issues/2351)) ([e10fc8e](https://github.com/getsphericon/sphericon/commit/e10fc8eb3953630383a1d23959e4c756d9516d99))


### Code Refactoring

* **automations:** a Step id is a UUID, from the contract to the column ([#2100](https://github.com/getsphericon/sphericon/issues/2100)) ([0ff7c80](https://github.com/getsphericon/sphericon/commit/0ff7c80e7ac70f58f4b324b57cd7cd7f54c78970))
* **broadcasts:** let the Broadcast table name its refusals ([#2153](https://github.com/getsphericon/sphericon/issues/2153)) ([805e5f9](https://github.com/getsphericon/sphericon/commit/805e5f9253501d72f3bf31da5e6de91b8086c98f))
* **consent:** one decoder, one row reader and Channel-keyed states for a Contact's consent ([#2281](https://github.com/getsphericon/sphericon/issues/2281)) ([2c146c1](https://github.com/getsphericon/sphericon/commit/2c146c1748396c112441387c51b3a7cd998dd62a))
* **lifecycle:** let a machine's table name its refusals ([#2136](https://github.com/getsphericon/sphericon/issues/2136)) ([fa59482](https://github.com/getsphericon/sphericon/commit/fa594825df840db5380c76fb63b6a5e724950386))
* **lifecycle:** let contact imports and second factors name their refusals ([#2146](https://github.com/getsphericon/sphericon/issues/2146)) ([a1da768](https://github.com/getsphericon/sphericon/commit/a1da76809aad15fdedea4467a3d15d65818de12b))

## [0.9.0](https://github.com/getsphericon/sphericon/compare/v0.8.0...v0.9.0) (2026-12-02)


### ⚠ BREAKING CHANGES

* **orchestration:** the skipped-by-reason counts of pruned figures move from columns to rows, and a Rule Firing's properties and results become jsonb. The migrations drop the per-reason columns. Upgrade: nothing to do, the migrations run at start; figures pruned before the upgrade keep their skipped total and lose its breakdown by reason.

### Bug Fixes

* **app:** start a development build on a database that has not run its migrations ([#2061](https://github.com/getsphericon/sphericon/issues/2061)) ([0884201](https://github.com/getsphericon/sphericon/commit/08842010419c058a5e997dc380445decc2c1957b))
* **editor:** format a message with the editor's own menu ([#2063](https://github.com/getsphericon/sphericon/issues/2063)) ([91acb6e](https://github.com/getsphericon/sphericon/commit/91acb6e3988c442def91831fcd082a6f9a80f0f5))


### Code Refactoring

* **orchestration:** simplify Broadcasts, Rules and Automations and their sending checks ([#2059](https://github.com/getsphericon/sphericon/issues/2059)) ([e43f604](https://github.com/getsphericon/sphericon/commit/e43f604662db615b89d5a0b4c292febfb9c777f1))

## [0.8.0](https://github.com/getsphericon/sphericon/compare/v0.7.0...v0.8.0) (2026-12-02)


### ⚠ BREAKING CHANGES

* **api:** every id in the APIs, webhook bodies, URLs and the command line is the row's key as a decimal string; the 8-character Workspace ids and the 22-character ids are refused, and the migration drops workspaces.public_id and instance_state.id_key. A link in a message sent before the Upgrade (unsubscribe, confirmation, click tracking) carries the old ids and no longer resolves. Upgrade: Run the migrations, and replace any stored Workspace or entity id with the key the API now returns (list the resources again).
* **revenue:** the `/site` Broadcast list stats and the Automation resource no longer carry `revenue`. Upgrade: nothing to do on the instance; a `/site` client reads a Broadcast's revenue from its single read and an Automation's from its report.
* label email open figures and report machine opens ([#2005](https://github.com/getsphericon/sphericon/issues/2005))
* postalAddress is now a nullable object in place of free text. Upgrade: Copy any free-text address, disarm marketing email and clear the address before upgrading. Re-enter its fields after upgrading, then re-arm marketing email.
* custom Presets must declare and test their reported notice kinds.
* **api:** a response carries every property it has, null when it has no value ([#1947](https://github.com/getsphericon/sphericon/issues/1947))
* **sending:** the limiter columns second_fill and day_fill are replaced by second_tokens and day_tokens, which start NULL, a full bucket; existing limiter state is not converted. Upgrade: stop every instance before the migration, since an older build fails on the dropped columns, then start the new build; every Provider limit and Send cap bucket starts full once, which forgives whatever debt it held.
* an Order's credit names its clicked message; old credited Orders are refused. Upgrade: reset a database holding credited Orders (`mise run db:reset`, `db:reset-test`).
* **automations:** an Automation version's `triggerEvent` is now `trigger: {kind: "event", action, filter?}`; the column trigger_event is renamed trigger_action. Upgrade: run the migrations; stored Triggers become Event matchers without a filter. API clients send `trigger: {kind: "event", action}` instead of `triggerEvent`.
* **automations:** an Automation version's Steps are a root path of typed Steps with ids; an Enrollment names its Step by id; Outbound messages, send keys, HTTP call ids and figures are keyed by version and Step id; Step records are kept for every Step.
* **db:** the migration history is collapsed into one init at schema Major 4, and every database made before it is refused at start and at `migrate`, since no release upgrades it. Upgrade: reset every database: in development run `mise run db:reset` and `db:reset-test`; the guard refuses an existing Instance's database, so back it up and run this release on a new one.
* **condition:** a Segment's and a Rule's Condition take a typed tree per place on /site, /api and MCP.
* **sending:** an Outbound message's `reason` is split into `skipped_reason` (one of the Skipped reasons) and `failure`, in the Outbound messages export (`skipped_reason`, `failure`) and in the Data export (`skippedReason`, `failure`). Upgrade: run the migrations. A skipped Outbound message whose reason is none of the Skipped reasons, or a pending or sent one with a reason, stops the migration: set it by hand, then migrate again. A client of the exports reads the two new keys instead of `reason`.
* the definition columns change type from text to jsonb, and a Segment's or a Rule version's Condition is required, the empty group when it has no tests.
* **identity:** GET /site/me/identities/{provider}/link is gone; a link starts with POST /site/me/identities/link and a proof of identity.

### Features

* add live tracking diagnostics and daily contact activity ([#2002](https://github.com/getsphericon/sphericon/issues/2002)) ([44d9be3](https://github.com/getsphericon/sphericon/commit/44d9be3e87d0032bec80bfb8e4e4ed84d6ceaf4c))
* **analyzers:** every switch and map on a Channel names every Channel (rule 19) ([#1866](https://github.com/getsphericon/sphericon/issues/1866)) ([95f5c90](https://github.com/getsphericon/sphericon/commit/95f5c906b4281fd6158d429d763e6f9bc8201201))
* **api:** a response carries every property it has, null when it has no value ([#1947](https://github.com/getsphericon/sphericon/issues/1947)) ([f7aa00b](https://github.com/getsphericon/sphericon/commit/f7aa00b25563562cd92bb491adc790c53e2b0f30))
* **api:** name every row by its key, the Workspace too ([#2057](https://github.com/getsphericon/sphericon/issues/2057)) ([eee9b87](https://github.com/getsphericon/sphericon/commit/eee9b87087b971e316bb3085ae2a6a1c753130d9))
* **authoring:** authors, the review before a send and Known hosts (ADR 0132) ([#1899](https://github.com/getsphericon/sphericon/issues/1899)) ([44b56cf](https://github.com/getsphericon/sphericon/commit/44b56cfdded146b31a36a8400102c052e0d5b5b0))
* **automations:** a Branch tests whether the Enrollment's own message was opened or clicked ([#1875](https://github.com/getsphericon/sphericon/issues/1875)) ([3692cd9](https://github.com/getsphericon/sphericon/commit/3692cd9fdb4f6305e31c9f582f3452f62d04c6fd))
* **automations:** a date Trigger and the Wait until Step (ADR 0126) ([#1864](https://github.com/getsphericon/sphericon/issues/1864)) ([d5b7697](https://github.com/getsphericon/sphericon/commit/d5b7697d8667e26ae17b66f756b7e2d0504b78dc))
* **automations:** hold Steps as a tree of typed Steps with ids, Step records and End (ADR 0122, 0124) ([#1852](https://github.com/getsphericon/sphericon/issues/1852)) ([ab20c91](https://github.com/getsphericon/sphericon/commit/ab20c91e6d7734544b6008320120a3fc9d44ea2e)), closes [#1558](https://github.com/getsphericon/sphericon/issues/1558) [#1559](https://github.com/getsphericon/sphericon/issues/1559) [#1560](https://github.com/getsphericon/sphericon/issues/1560) [#1561](https://github.com/getsphericon/sphericon/issues/1561) [#1562](https://github.com/getsphericon/sphericon/issues/1562)
* **automations:** keep an HTTP step's JSON response for later Steps as http.&lt;name&gt; (ADR 0161) ([#1886](https://github.com/getsphericon/sphericon/issues/1886)) ([e5268ea](https://github.com/getsphericon/sphericon/commit/e5268eaabac8258b0a8aefc6097b185fe270f372)), closes [#1456](https://github.com/getsphericon/sphericon/issues/1456)
* **automations:** match Events by filter, enroll again by policy and key, mark send-locked writes ([#1854](https://github.com/getsphericon/sphericon/issues/1854)) ([2de9282](https://github.com/getsphericon/sphericon/commit/2de92820a753ca384a05f09c8518c8e92fdc146f))
* **automations:** the Step tree with Branch, Split, End and the editor on it (ADR 0122, 0124) ([#1861](https://github.com/getsphericon/sphericon/issues/1861)) ([8e472d8](https://github.com/getsphericon/sphericon/commit/8e472d8e3155b97fcca889a4eea6dba0a8f7258c)), closes [#1547](https://github.com/getsphericon/sphericon/issues/1547) [#1563](https://github.com/getsphericon/sphericon/issues/1563) [#1564](https://github.com/getsphericon/sphericon/issues/1564) [#1565](https://github.com/getsphericon/sphericon/issues/1565) [#1566](https://github.com/getsphericon/sphericon/issues/1566) [#1567](https://github.com/getsphericon/sphericon/issues/1567) [#1568](https://github.com/getsphericon/sphericon/issues/1568)
* **automations:** wait for event and the kept awaited event (ADR 0124, 0136) ([#1881](https://github.com/getsphericon/sphericon/issues/1881)) ([f2371ad](https://github.com/getsphericon/sphericon/commit/f2371add8f9d55fe64244e25afc8dc20b50fe126))
* **broadcasts:** cancel a sending Broadcast ([#1540](https://github.com/getsphericon/sphericon/issues/1540)) ([261bc5d](https://github.com/getsphericon/sphericon/commit/261bc5df6fd545eb8775fd43fdcd6aaa0e9639f1)), closes [#1435](https://github.com/getsphericon/sphericon/issues/1435)
* **broadcasts:** freeze a cancelled Broadcast past the messages retention window ([#1612](https://github.com/getsphericon/sphericon/issues/1612)) ([69a39e5](https://github.com/getsphericon/sphericon/commit/69a39e525cbe5b5c74fb39e47774fd700e52a81b))
* **broadcasts:** give each channel its own create page ([223b848](https://github.com/getsphericon/sphericon/commit/223b848e5888418b62dea8fad7c5b1ff0a269359))
* **broadcasts:** search the broadcast list by name ([1d8e7f5](https://github.com/getsphericon/sphericon/commit/1d8e7f5044b1962766fe1c6c281f8357b8ce5a67))
* **broadcasts:** show channel icons on the new broadcast page ([3483acd](https://github.com/getsphericon/sphericon/commit/3483acd42916e909fa9f763d4a5faeebcc177a01))
* **conditions:** name the condition builder's controls from the catalog ([#1944](https://github.com/getsphericon/sphericon/issues/1944)) ([1229342](https://github.com/getsphericon/sphericon/commit/1229342afc0a09cde3941c47ccecf52e79d73a1b))
* **condition:** type a Condition's shape by the place it is used (ADR 0181) ([#1851](https://github.com/getsphericon/sphericon/issues/1851)) ([7f50298](https://github.com/getsphericon/sphericon/commit/7f502983724b96a1972a26cec4dffb2ca2807c16))
* **confirmations:** send the double opt-in confirmation email on a Confirmation request (ADR 0013) ([#1865](https://github.com/getsphericon/sphericon/issues/1865)) ([9b3d8bc](https://github.com/getsphericon/sphericon/commit/9b3d8bc493cf45a005c39770f20dfb61d9ded6a0))
* **console:** check every page and modal with axe-core in both color schemes ([#2030](https://github.com/getsphericon/sphericon/issues/2030)) ([541c686](https://github.com/getsphericon/sphericon/commit/541c686caccffc0dec9a907447b5374147f52311)), closes [#1430](https://github.com/getsphericon/sphericon/issues/1430)
* **contacts:** a Workspace's Control group receives no marketing, and its report compares Orders (ADR 0163) ([#1888](https://github.com/getsphericon/sphericon/issues/1888)) ([4d6848d](https://github.com/getsphericon/sphericon/commit/4d6848d16de1f4cae5af4066e488a176eddd6ea5))
* **contacts:** import Contacts from a mapped CSV and export them as a streamed CSV ([#1882](https://github.com/getsphericon/sphericon/issues/1882)) ([b8bb3f7](https://github.com/getsphericon/sphericon/commit/b8bb3f7644dc9856f93a13fb72f3059b3d5c1116))
* **contacts:** keep Edit beside one Actions menu on a contact and offer its actions per row ([6e94c1a](https://github.com/getsphericon/sphericon/commit/6e94c1a288762507dc23ccc554cb077c8bc3a2e4))
* derive MCP tool hints and send access from operation effects ([#1982](https://github.com/getsphericon/sphericon/issues/1982)) ([78bd8a3](https://github.com/getsphericon/sphericon/commit/78bd8a321905d295380ab9ab38d451b191294f3b))
* **ee:** fan the all-Workspace jobs out into a job per Workspace ([#1627](https://github.com/getsphericon/sphericon/issues/1627)) ([abd40bc](https://github.com/getsphericon/sphericon/commit/abd40bc4a728a7d468f492564c42881189b78785))
* enforce exhaustive Channel decisions in if statements ([#1976](https://github.com/getsphericon/sphericon/issues/1976)) ([8a5a8f5](https://github.com/getsphericon/sphericon/commit/8a5a8f548519b3d54b43e1838795b74fda99ac23)), closes [#1885](https://github.com/getsphericon/sphericon/issues/1885)
* engagement tracking consent per Destination and unknown engagement history (ADR 0120, ADR 0123) ([#1859](https://github.com/getsphericon/sphericon/issues/1859)) ([cb10ae9](https://github.com/getsphericon/sphericon/commit/cb10ae96601b81f3bb715b747b015f90b63eff07))
* expose Needs attention through the API, MCP and webhooks ([#2003](https://github.com/getsphericon/sphericon/issues/2003)) ([206e983](https://github.com/getsphericon/sphericon/commit/206e983c48ab660b8a90f6429f174b592828c2b9))
* filter the Events a Condition's event test counts by their properties (ADR 0153) ([#1862](https://github.com/getsphericon/sphericon/issues/1862)) ([1e2b462](https://github.com/getsphericon/sphericon/commit/1e2b46219971d4058f2c9b6c7e7dc4d3b6747dc2))
* group table commands in an Actions menu ([#1999](https://github.com/getsphericon/sphericon/issues/1999)) ([9636f5e](https://github.com/getsphericon/sphericon/commit/9636f5e4a12cb26d07d6bfc87dcf10f5ed3d17d1))
* import contacts in a modal from the contacts list ([1d8355b](https://github.com/getsphericon/sphericon/commit/1d8355b1fc5f435bbb32491f48ef413a31e9c29d))
* improve console navigation and notification accessibility ([#1979](https://github.com/getsphericon/sphericon/issues/1979)) ([9505b0c](https://github.com/getsphericon/sphericon/commit/9505b0c0911b51a2641e557fe3919121b4bc4d49)), closes [#1429](https://github.com/getsphericon/sphericon/issues/1429)
* label email open figures and report machine opens ([#2005](https://github.com/getsphericon/sphericon/issues/2005)) ([b076270](https://github.com/getsphericon/sphericon/commit/b07627075b2e122c04d8254c7aeac04f7e173040))
* link activity events to contact timelines ([#1980](https://github.com/getsphericon/sphericon/issues/1980)) ([b2fa123](https://github.com/getsphericon/sphericon/commit/b2fa1230ad03428b60ede78ecbdb0067e109f627))
* **lint:** content checks over the message (ADR 0188) ([#1887](https://github.com/getsphericon/sphericon/issues/1887)) ([ec2a5b4](https://github.com/getsphericon/sphericon/commit/ec2a5b4e91e681ebf75f0f48059c9d07e985a09f)), closes [#1738](https://github.com/getsphericon/sphericon/issues/1738) [#1759](https://github.com/getsphericon/sphericon/issues/1759) [#1760](https://github.com/getsphericon/sphericon/issues/1760) [#1761](https://github.com/getsphericon/sphericon/issues/1761) [#1762](https://github.com/getsphericon/sphericon/issues/1762) [#1763](https://github.com/getsphericon/sphericon/issues/1763)
* **lists:** align view controls and filter workspace collections ([#2004](https://github.com/getsphericon/sphericon/issues/2004)) ([2c70357](https://github.com/getsphericon/sphericon/commit/2c703572940fe2295d152bc8b80bafc0f04faa76))
* **mise:** check:vet, go vet of the changed packages and their importers ([#1926](https://github.com/getsphericon/sphericon/issues/1926)) ([d4d1571](https://github.com/getsphericon/sphericon/commit/d4d157153f279a7a0ae4a517bf6cce072f7783b2))
* notify account owners of email and password changes ([#1986](https://github.com/getsphericon/sphericon/issues/1986)) ([5f0a10a](https://github.com/getsphericon/sphericon/commit/5f0a10a15888a087e21024e6ded8420786bbadf1))
* organize workspace channels under settings ([#1983](https://github.com/getsphericon/sphericon/issues/1983)) ([7b3bdb5](https://github.com/getsphericon/sphericon/commit/7b3bdb5e4d02e127a7c851367d5c7a5979549468))
* refuse a signing secret that cannot sign; update npm and Go dependencies, dbcleaner v2 ([#1735](https://github.com/getsphericon/sphericon/issues/1735)) ([b2aad76](https://github.com/getsphericon/sphericon/commit/b2aad760d6b7c0bb90b412943e5e6703e7cac5d1))
* reset the dev stack with fixtures in one command ([916db7d](https://github.com/getsphericon/sphericon/commit/916db7db53890359b6e05900a369a2ed4dfbef49))
* **revenue:** show orders and revenue in the reports, not in the lists ([#2020](https://github.com/getsphericon/sphericon/issues/2020)) ([c3c8048](https://github.com/getsphericon/sphericon/commit/c3c8048a27db49b97d0dade1d4bf821435f15a74))
* scroll overflowing contact filters in the toolbar ([2a007e1](https://github.com/getsphericon/sphericon/commit/2a007e1f63cc09561aa8e0b4e01623c52a53fbd1))
* **sending-domains:** check SES envelope DNS and report broken MAIL FROM ([#1995](https://github.com/getsphericon/sphericon/issues/1995)) ([ea51419](https://github.com/getsphericon/sphericon/commit/ea51419f273e77637ea892a4e98d5fef6fecc076))
* **sending-domains:** show each email Integration's envelope instead of an SPF record (ADR 0184) ([#1884](https://github.com/getsphericon/sphericon/issues/1884)) ([26d6db6](https://github.com/getsphericon/sphericon/commit/26d6db6065dcebd391d8740327e8176eb3e2ecc1))
* **sending:** count the Complaint rate over providers that report complaints ([#2022](https://github.com/getsphericon/sphericon/issues/2022)) ([951cddb](https://github.com/getsphericon/sphericon/commit/951cddbcc566ffaa9b776cc7b63581a26256abbe))
* **sending:** hold marketing sends to a Sending window and a Frequency cap (ADR 0134, 0137, 0178) ([#1869](https://github.com/getsphericon/sphericon/issues/1869)) ([e9dd411](https://github.com/getsphericon/sphericon/commit/e9dd411e477989a6473230149e2bdc12cb96d9f1))
* show active grid filters and reset table views ([#1997](https://github.com/getsphericon/sphericon/issues/1997)) ([0f64b98](https://github.com/getsphericon/sphericon/commit/0f64b98b295ba71b3963a70b766ad8937c008510))
* show and clear active contact filters ([7e34182](https://github.com/getsphericon/sphericon/commit/7e341824c798254532b82a02d2e259e570607473))
* show local service URLs after dev startup ([#1977](https://github.com/getsphericon/sphericon/issues/1977)) ([29c9afb](https://github.com/getsphericon/sphericon/commit/29c9afb7c5e02f30887987217bff1310d0c67d30))
* show pending invitations in a team settings tab ([#1992](https://github.com/getsphericon/sphericon/issues/1992)) ([4ad5796](https://github.com/getsphericon/sphericon/commit/4ad5796a971fa6c1c9ec23a8977edefa96d35572))
* show recent deliveries on the webhook detail page ([#1993](https://github.com/getsphericon/sphericon/issues/1993)) ([35fae07](https://github.com/getsphericon/sphericon/commit/35fae07b8e4cbacbef16a7ed42be18e43a45f817))
* store definition documents as typed jsonb (ADR 0169) ([#1578](https://github.com/getsphericon/sphericon/issues/1578)) ([9365274](https://github.com/getsphericon/sphericon/commit/93652749be11742296ab2859ba77277d23b1908f))
* streamline the contacts table and filter toolbar ([b897b2a](https://github.com/getsphericon/sphericon/commit/b897b2a539f1d5579e7eb99fb55b1f942eb3bca7))
* structure workspace postal addresses by country ([#1996](https://github.com/getsphericon/sphericon/issues/1996)) ([f6571c6](https://github.com/getsphericon/sphericon/commit/f6571c604c28f482a7769f51141344fe8634cc73))
* suppress email destinations after repeated mailbox bounces ([#1988](https://github.com/getsphericon/sphericon/issues/1988)) ([3b7866c](https://github.com/getsphericon/sphericon/commit/3b7866cc361b901c5b778d716938fb0b59cf64c3))
* surface workspace channels and broadcasts in navigation ([#1981](https://github.com/getsphericon/sphericon/issues/1981)) ([1a0c106](https://github.com/getsphericon/sphericon/commit/1a0c106af55b2e1627ced0f5f70a130c083ee375))
* **ticketcheck:** accept a spec's slice as a wait, hold unsliced specs and Blocked by lines without an edge ([#1626](https://github.com/getsphericon/sphericon/issues/1626)) ([4c0d757](https://github.com/getsphericon/sphericon/commit/4c0d7571fd3485a9b31338978cc10e5b6d534309))
* **ticketcheck:** hold a ticket that names an unbuilt ADR by one of its terms ([#1644](https://github.com/getsphericon/sphericon/issues/1644)) ([39f03cc](https://github.com/getsphericon/sphericon/commit/39f03cc6328a9b861c69e3138c07116fd0b31fa3))
* **ticketcheck:** print the graph of open tickets with mise run tickets:graph ([#1628](https://github.com/getsphericon/sphericon/issues/1628)) ([743f400](https://github.com/getsphericon/sphericon/commit/743f400113e6a5121936be4ddbb27283f4517224))
* **ticketcheck:** report hand-offs to sliced specs ([0bd740d](https://github.com/getsphericon/sphericon/commit/0bd740d898960123962563b2d5c11535156d488a)), closes [#1768](https://github.com/getsphericon/sphericon/issues/1768)
* **tracking:** link identity tokens on tracked links (ADR 0160) ([#1874](https://github.com/getsphericon/sphericon/issues/1874)) ([2ec45c8](https://github.com/getsphericon/sphericon/commit/2ec45c8bd88bf3c1095c4d199939823dfb1c37f9))
* **ui:** build every page on PageHeader and group its header controls ([#2055](https://github.com/getsphericon/sphericon/issues/2055)) ([93a8d3f](https://github.com/getsphericon/sphericon/commit/93a8d3fbd0742d4c2cc995d316d1d15a026c4e10))
* **ui:** drop the end period of a one-sentence string ([caca279](https://github.com/getsphericon/sphericon/commit/caca27950090123c0b219ffb387af2f6b24a144d))
* **ui:** give every collection the contacts page header ([3894d20](https://github.com/getsphericon/sphericon/commit/3894d2030b123cab167f70ba9e08e438462e8115))
* **ui:** group contact creation actions beside the title ([8bf5cf1](https://github.com/getsphericon/sphericon/commit/8bf5cf15b54b16b3521615349bc110268fdbe222))
* **ui:** import contacts from the list and share its page header across pages ([#2007](https://github.com/getsphericon/sphericon/issues/2007)) ([3894d20](https://github.com/getsphericon/sphericon/commit/3894d2030b123cab167f70ba9e08e438462e8115))
* **ui:** one layout for page headers, resource actions and table toolbars ([#2024](https://github.com/getsphericon/sphericon/issues/2024)) ([62b98db](https://github.com/getsphericon/sphericon/commit/62b98db6e15fee84066689b9fa2844a0dc169dd3))
* **ui:** put header control icons at the left and add through a split button ([41da0db](https://github.com/getsphericon/sphericon/commit/41da0dbceeeb22f91e5bd798d341fb1680bc7e68))
* **ui:** show a broadcast report as key figures over one tabbed table ([#2058](https://github.com/getsphericon/sphericon/issues/2058)) ([e3e06ff](https://github.com/getsphericon/sphericon/commit/e3e06ff6cb1e82079f77062c2ba780595b144746))
* unify workspace table headers and column filters ([#1991](https://github.com/getsphericon/sphericon/issues/1991)) ([4618f18](https://github.com/getsphericon/sphericon/commit/4618f180241e3fd0f694f4eb594ca8f06bd55c69))
* use the same Actions menu across data grids ([#2001](https://github.com/getsphericon/sphericon/issues/2001)) ([cf8c3c4](https://github.com/getsphericon/sphericon/commit/cf8c3c49b09705b04bb2a5d4ded5c4af33de4f55))
* **workspaces:** turn on confirmed opt-in with its confirmation email and grandfathering ([#1643](https://github.com/getsphericon/sphericon/issues/1643)) ([b669c15](https://github.com/getsphericon/sphericon/commit/b669c15fe1b436f459ebb979ef7b21a5867f5406))


### Bug Fixes

* **broadcasts:** drop the end periods of the channel card captions ([fbb565e](https://github.com/getsphericon/sphericon/commit/fbb565e599cd464bd4816199b1a3028511a56298))
* check generated core ports and prepare Brand kit saves once ([#1978](https://github.com/getsphericon/sphericon/issues/1978)) ([e855368](https://github.com/getsphericon/sphericon/commit/e855368e7d84ddca3be666498ede9a7e56eb4479))
* **cli:** report a usage error in one line instead of the help page and a logged fault ([#1898](https://github.com/getsphericon/sphericon/issues/1898)) ([bc3cd48](https://github.com/getsphericon/sphericon/commit/bc3cd48f202f4f55a1b75b3fac3b1d0d0d9aaedf))
* compact the contacts search inputs ([7f3073e](https://github.com/getsphericon/sphericon/commit/7f3073ea9891a09004a4b569dabc4c6cefe6f8b0))
* **console:** center the Live switch beside event filters ([b2570d1](https://github.com/getsphericon/sphericon/commit/b2570d176fdc36ef44c9ac24d47ce685ebe5c459))
* **contacts:** center the contact header actions on the title line ([cf24b96](https://github.com/getsphericon/sphericon/commit/cf24b9661d3fe800b10eba5c972449cb4602e317))
* **contacts:** organize profile actions by context and screen size ([5e714ac](https://github.com/getsphericon/sphericon/commit/5e714ac523c85a7d887cc229af107dbd8f7bd918))
* **contacts:** restore standard tabs on contact profiles ([325ba60](https://github.com/getsphericon/sphericon/commit/325ba604f3d538c4094ff0a4dfab46aff2a433e0))
* **contacts:** shrink the contact header avatar to fit the title line ([a16eb0a](https://github.com/getsphericon/sphericon/commit/a16eb0a874dd14487965fe73d3da213d82d02fff))
* **db:** apply pending migrations below the current version ([d56ae21](https://github.com/getsphericon/sphericon/commit/d56ae2138ab3f77f44fe67f61c9321e2bb79195f))
* **dev:** give the demo storefront the Demo site token the fixtures hash ([#1820](https://github.com/getsphericon/sphericon/issues/1820)) ([ff22f37](https://github.com/getsphericon/sphericon/commit/ff22f370670f6956bbcf80397f7f0eb763a2fa38))
* **engagement:** an open through Gmail's or Yahoo's display proxy is the person's ([#1785](https://github.com/getsphericon/sphericon/issues/1785)) ([11481f4](https://github.com/getsphericon/sphericon/commit/11481f4ff3cd982c21d46bc9100672e5cba4d2e7))
* **fixtures:** keep sequences ahead of surviving rows on every load ([#1873](https://github.com/getsphericon/sphericon/issues/1873)) ([f184f0d](https://github.com/getsphericon/sphericon/commit/f184f0d934015215d62c70fd07b8528c762f8086))
* give distinct screens their own routes ([#1987](https://github.com/getsphericon/sphericon/issues/1987)) ([cab4cda](https://github.com/getsphericon/sphericon/commit/cab4cdaee5375f4484754e8cef1fd364929406fc))
* **identity:** a Second factor reset needs the right in every Workspace of the member and tells them ([#1541](https://github.com/getsphericon/sphericon/issues/1541)) ([55210e2](https://github.com/getsphericon/sphericon/commit/55210e25f5fd83a364434be6f1399300ddf83736))
* **identity:** linking a Sign-in provider asks for a fresh proof and mails the owner ([#1542](https://github.com/getsphericon/sphericon/issues/1542)) ([751f278](https://github.com/getsphericon/sphericon/commit/751f278a02cd8b7d5535c521e3ed8660480b6f95))
* **jobs:** settle refused sends and hold the Integration on an email account refusal ([#2032](https://github.com/getsphericon/sphericon/issues/2032)) ([0cb3249](https://github.com/getsphericon/sphericon/commit/0cb32490ac84b628f063bffc029e0547497e9cdb))
* keep the secret rotation from writing between an edit's read and write ([#1583](https://github.com/getsphericon/sphericon/issues/1583)) ([54cf4a9](https://github.com/getsphericon/sphericon/commit/54cf4a9d638f7a6a41fb6cd001e7d99eaf8a00ec)), closes [#1480](https://github.com/getsphericon/sphericon/issues/1480)
* **kernel:** hold an origin's internationalized host in punycode ([#1946](https://github.com/getsphericon/sphericon/issues/1946)) ([bda57ae](https://github.com/getsphericon/sphericon/commit/bda57ae08aac5b358f67b8516530f5929bb2bf37))
* link the Brightpath suppression to Liam Chen ([2e505d4](https://github.com/getsphericon/sphericon/commit/2e505d456411ecac3e9f85f58740ffaa40065613))
* **mcp:** the win-back and domain set-up prompts follow ADRs 0123 and 0184 ([#1883](https://github.com/getsphericon/sphericon/issues/1883)) ([3cae72f](https://github.com/getsphericon/sphericon/commit/3cae72f10b4f19b57326f0c9fdbec893437967c9))
* **mise:** let check:vet pass knip and tsc ([#1929](https://github.com/getsphericon/sphericon/issues/1929)) ([d224a55](https://github.com/getsphericon/sphericon/commit/d224a55f8a305af3d9441a9716d0671f57b39193))
* **mise:** trim the Go build cache on every db:up, least recently used first ([#2017](https://github.com/getsphericon/sphericon/issues/2017)) ([260e48e](https://github.com/getsphericon/sphericon/commit/260e48e3120f5aa4aae4a03a4b01da7d06d11c5f))
* move the invite action to the team header ([d91955b](https://github.com/getsphericon/sphericon/commit/d91955b57c0f8afbefdaaa8d00f85a7d04bd3883))
* open channel settings from directory rows ([21108e8](https://github.com/getsphericon/sphericon/commit/21108e837284afcb5f71fbb7affde0594c23fd85))
* open linked contact profiles from suppression rows and related lists ([#1989](https://github.com/getsphericon/sphericon/issues/1989)) ([aff12c0](https://github.com/getsphericon/sphericon/commit/aff12c0756966ad9e28a4ef660138dfaee18005f))
* preserve the pointer cursor over channel names ([f3a254c](https://github.com/getsphericon/sphericon/commit/f3a254c97e499fea6ee7b7c3bc6ded7c0c6914e5))
* **sending-domains:** find DMARC by RFC 9989's DNS tree walk ([#1880](https://github.com/getsphericon/sphericon/issues/1880)) ([c1f4728](https://github.com/getsphericon/sphericon/commit/c1f4728306b7ca5b8b8820bda7fe78243cab5c37))
* **sending:** keep the Mailbox provider of domains that retained messages name ([#2034](https://github.com/getsphericon/sphericon/issues/2034)) ([d5a3ad6](https://github.com/getsphericon/sphericon/commit/d5a3ad6e802ca1414fd3b5c3270ab3b6c9e899e3))
* **sending:** keep the send limit buckets in messages, so a raised ceiling keeps a debt in messages ([#1860](https://github.com/getsphericon/sphericon/issues/1860)) ([f9a6f8a](https://github.com/getsphericon/sphericon/commit/f9a6f8a3c95e34276bb6d76f570d8ba2a8c96e7f))
* **sending:** link the zone database into the binary so every zone loads ([#1879](https://github.com/getsphericon/sphericon/issues/1879)) ([d7bd581](https://github.com/getsphericon/sphericon/commit/d7bd581cc53ac7ad095dbe1f08476be2c22026ba))
* show channel icons and status badges in settings ([845ddba](https://github.com/getsphericon/sphericon/commit/845ddba3f31fb18e020a9e8c2afe98545d45adcf))
* show only grid filters in the contacts filter summary ([5021e03](https://github.com/getsphericon/sphericon/commit/5021e03edbbf9e968c68de7ff10204d4c16db2eb))
* **staff:** carry a null actor id on a system or CLI suspension, and repair [#1947](https://github.com/getsphericon/sphericon/issues/1947)'s assertions ([#1973](https://github.com/getsphericon/sphericon/issues/1973)) ([2323d85](https://github.com/getsphericon/sphericon/commit/2323d856d1d0686e2a70b7652727fd8b0cdedb53))
* **test:** keep internal/app tests off the dev stack's metrics port ([612f1d7](https://github.com/getsphericon/sphericon/commit/612f1d719c1e84e46acdc947fcdc5fa82aa6022e))
* **ui:** align Actions buttons and group contact events with their toolbar ([2a9fa1b](https://github.com/getsphericon/sphericon/commit/2a9fa1b4cca3c4ba0f52f799cac7e4bd180fc831))
* **ui:** align list and table toolbar spacing ([9fbc226](https://github.com/getsphericon/sphericon/commit/9fbc226d1799954eb23ba283c8f89812591a9a7b))
* **ui:** bring the remaining section header controls to the header standard ([#2053](https://github.com/getsphericon/sphericon/issues/2053)) ([2862dd0](https://github.com/getsphericon/sphericon/commit/2862dd0073f8bec0957a409cca15dd33f34de5cc))
* **ui:** describe the broadcast create page under its title ([e6bda0e](https://github.com/getsphericon/sphericon/commit/e6bda0e38107bdcd7408f7fd2982e3df34ab8e14))
* **ui:** drop the person icon beside the avatar in the user menu ([2966457](https://github.com/getsphericon/sphericon/commit/2966457b25c87a2443f485324d4c9f37cb0b8ecf))
* **ui:** keep default search params out of the URL ([#2041](https://github.com/getsphericon/sphericon/issues/2041)) ([a2f6418](https://github.com/getsphericon/sphericon/commit/a2f6418480b73d79a9d6e2aa263313ae560a6ddc))
* **ui:** keep the contact entry menu consistent and understated ([8b77f4c](https://github.com/getsphericon/sphericon/commit/8b77f4c17960862ce058a2195fedac17c19c11a3))
* **ui:** keep the next view's empty state off an empty list while it loads ([b35a8b0](https://github.com/getsphericon/sphericon/commit/b35a8b075edc8993501dfa642ec54acb964f592f))
* **ui:** make contact entry points discoverable ([39ae28e](https://github.com/getsphericon/sphericon/commit/39ae28e253f4d9da1b151cfb3d97358329800bdd))
* **ui:** match archive view switch to compact toolbar controls ([a0d7966](https://github.com/getsphericon/sphericon/commit/a0d7966542ecaa32d559f3a805514b805364b676))
* **ui:** match heading action buttons to the contacts page ([669d6f5](https://github.com/getsphericon/sphericon/commit/669d6f5953f89ed0c229a896f71e8d929b10fdbf))
* **ui:** open a resource page's actions menu with a chevron ([5a11b7e](https://github.com/getsphericon/sphericon/commit/5a11b7ee96cc30969034c0026785cb039573b841))
* **ui:** open menus with Mantine's focus placeholder, not a highlighted first item ([19ff876](https://github.com/getsphericon/sphericon/commit/19ff876b64cbe6d5195e47a3dc94ab62019c40b5))
* **ui:** scale headings with viewport width ([3fd12e7](https://github.com/getsphericon/sphericon/commit/3fd12e7f8393309015ad1928258f5e80b3c12e90))
* **ui:** shorten the contacts menu label to Add ([0844440](https://github.com/getsphericon/sphericon/commit/0844440f5399d5cf868c7385d8f4c85442136694))
* **ui:** show the daily activity timeline above contact events ([9a80ea8](https://github.com/getsphericon/sphericon/commit/9a80ea867cc85d49fdac1c0b90cbd7aa7671045a))
* **ui:** slightly shorten the contacts heading divider ([c431a50](https://github.com/getsphericon/sphericon/commit/c431a5081f7f6e6844f0d50e729a59cfe67dfcc4))
* **ui:** standardize list filter sizes and placeholders ([#2006](https://github.com/getsphericon/sphericon/issues/2006)) ([678e261](https://github.com/getsphericon/sphericon/commit/678e261d9bd5c78b9ee9f04e07bc125f726e4436))
* **ui:** stop the API keys page repeating its title as a section ([#2012](https://github.com/getsphericon/sphericon/issues/2012)) ([a562cdb](https://github.com/getsphericon/sphericon/commit/a562cdb00b2730ceed8b2bf589f649415d8682a1))
* **ui:** stretch the contact divider to the heading height ([0c7c993](https://github.com/getsphericon/sphericon/commit/0c7c99314e90fd95c17d5eeda9ec9fe4f199d843))
* **ui:** use a plus in the contact add menu ([b6ad805](https://github.com/getsphericon/sphericon/commit/b6ad805eed1a69102a08196b76f00bc1a9394f99))
* **ui:** use an overflow menu for contact actions ([d998b08](https://github.com/getsphericon/sphericon/commit/d998b0883e890c7fa786f0cf670c4166c3098e61))
* use consistent level-one headings for app pages ([#1990](https://github.com/getsphericon/sphericon/issues/1990)) ([56770ed](https://github.com/getsphericon/sphericon/commit/56770ed5a72de789fc750f66e0af7be8a4682207))
* use the shared pointer cursor for interactive controls ([d10e167](https://github.com/getsphericon/sphericon/commit/d10e167af522520a1f8697eafd60ed4668006d04))
* **workspaces:** keep the confirmed opt-in switch once its Confirmations are recorded ([#1672](https://github.com/getsphericon/sphericon/issues/1672)) ([f5d61d2](https://github.com/getsphericon/sphericon/commit/f5d61d22b0e3ca54d043d758c4b87186fa69beea))


### Performance Improvements

* **addresscheck:** generate the address lists instead of linking email-verifier's init ([#1895](https://github.com/getsphericon/sphericon/issues/1895)) ([053d127](https://github.com/getsphericon/sphericon/commit/053d12775a8cae520a5cb6d050b8e5354a8e915f))
* **automations:** decode a version's steps once per write, not on every step ([#1962](https://github.com/getsphericon/sphericon/issues/1962)) ([5c40566](https://github.com/getsphericon/sphericon/commit/5c405666c0ea28dfd2fc0a07156f0fa5ba9880e2))
* **contacts:** read and lock each row of the contacts context once per operation ([#2038](https://github.com/getsphericon/sphericon/issues/2038)) ([38144bc](https://github.com/getsphericon/sphericon/commit/38144bcd8e6209c16440eae9109815166aa04702))
* **doctor:** run the independent checks at once and the DKIM lookups in parallel ([#1893](https://github.com/getsphericon/sphericon/issues/1893)) ([7728c0b](https://github.com/getsphericon/sphericon/commit/7728c0b074dddbcea31691f84ab9d1ae3e1d2f26))
* **ent:** condition a revised update on changing its row instead of reading it first ([#1908](https://github.com/getsphericon/sphericon/issues/1908)) ([e711523](https://github.com/getsphericon/sphericon/commit/e711523a47524e46144d85d177f71d9a3112956c))
* **ent:** verify a write's references in one statement and enforce the schema's unwritten rules ([#1909](https://github.com/getsphericon/sphericon/issues/1909)) ([08a5f15](https://github.com/getsphericon/sphericon/commit/08a5f15d4fff0fe500549f85776b295250d68ced))
* **mise:** share the Go build cache across worktrees and wait for CI in one task ([#1924](https://github.com/getsphericon/sphericon/issues/1924)) ([0f25cd5](https://github.com/getsphericon/sphericon/commit/0f25cd582e613cd659b0af6234bf04656e339ea0))
* **reputation:** count each figure in one query grouped by Sending domain ([#2050](https://github.com/getsphericon/sphericon/issues/2050)) ([b178fdc](https://github.com/getsphericon/sphericon/commit/b178fdc37bf4ebc838261f2ab926ef90e0fcc214))
* **retention:** delete each prune batch in one statement and bound the unbatched prunes ([#2028](https://github.com/getsphericon/sphericon/issues/2028)) ([85b47ec](https://github.com/getsphericon/sphericon/commit/85b47ec15109f934052a2c8c797884ba19a89f27))


### Miscellaneous Chores

* **db:** collapse the migration history, the project carries no legacy ([#1853](https://github.com/getsphericon/sphericon/issues/1853)) ([38db877](https://github.com/getsphericon/sphericon/commit/38db8772893da50dafa71532e38ca55b1f6141f3))


### Code Refactoring

* **sending:** make the Skipped reasons and the Deferral causes closed lists ([#1719](https://github.com/getsphericon/sphericon/issues/1719)) ([8d1253a](https://github.com/getsphericon/sphericon/commit/8d1253a12ec1456d8db9cc00a2db733c447ef850))

## [0.7.0](https://github.com/getsphericon/sphericon/compare/v0.6.0...v0.7.0) (2026-11-17)


### ⚠ BREAKING CHANGES

* **schema:** the job-written columns of integrations, webhook_endpoints and workspaces move to the new tables integration_provider_state, webhook_endpoint_health and workspace_standing. Upgrade: Run the migrations; each owner's state is copied to its new row before the columns go.
* **config:** no .env file and no `_FILE` variable is read, and the chart's secretFiles is gone. SPHERICON_ENV defaults to production. The retention and live-window variables are Go durations (SPHERICON_EVENTS_RETENTION, SPHERICON_MESSAGES_RETENTION, SPHERICON_UNVERIFIED_USER_RETENTION, SPHERICON_EVENT_LIVE_WINDOW, SPHERICON_TEST_INBOX_RETENTION), lists are comma-separated, the System sender's name is SPHERICON_SYSTEM_EMAIL_FROM_NAME and DO_NOT_TRACK is a boolean. Upgrade: set every variable in the process environment (move a `.env` file's values into the deployment's environment and a `_FILE` secret into a variable; in the Helm chart, put the secrets of secretFiles into existingSecret); set SPHERICON_ENV=production where it was unset; rename SPHERICON_<X>_RETENTION_DAYS to SPHERICON_<X>_RETENTION and SPHERICON_EVENT_LIVE_WINDOW_HOURS to SPHERICON_EVENT_LIVE_WINDOW with a Go duration (400 days is 9600h); write lists with commas only; move a display name from SPHERICON_SYSTEM_EMAIL_FROM to SPHERICON_SYSTEM_EMAIL_FROM_NAME.
* **tracking:** an Identify through the collect key no longer replaces or clears a Contact's values, fills no alias key of a Contact that exists, defines no Custom field and moves no Visitor of another Contact, and a Visitor's Telegram chat no longer reaches its Contact. Upgrade: Run the migrations, and define in the app the Custom fields the tracker's traits write.
* **suspension:** the column instance_state.default_send_cap moves to the new table default_send_cap.
* **workspaces:** changing a Workspace's settings on /site requires the `revision` it was read with; a stale one is a 409 revision_changed. GET /api/workspace answers its revision.
* **integrations:** updating an Integration on /api or through MCP requires the `revision` it was read with; an update without it is refused, and one with a stale revision is a 409 revision_changed.
* **brand-kit:** saving the Brand kit on /site requires the `revision` it was read with, 1 for a kit not saved yet; a stale one is a 409 revision_changed.
* **webhooks:** on /api and through MCP, updating a Custom field or a Webhook requires the `revision` it was read with; an update without it is refused, and one with a stale revision is a 409 revision_changed. Upgrade: read the Custom field or Webhook before updating it and send its `revision` with the update.
* **contacts:** updating a Contact on /api or through MCP requires the `revision` it was read with; an update without it is refused, and one with a stale revision is a 409 revision_changed.
* **broadcasts:** on /api and through MCP, updating a Broadcast, setting its segment and scheduling it require the `revision` it was read with; a request without it is refused, and one with a stale revision is a 409 revision_changed. Upgrade: read the Broadcast before changing or scheduling it and send its `revision`; send the `revision` of each answer with the next write.
* **segments:** updating a Segment on /api or through MCP requires the `revision` it was read with; an update without it is refused, and one with a stale revision is a 409 revision_changed.
* **automations:** updating, publishing or reverting an Automation or a Rule on /api or through MCP requires the `revision` it was read with; a stale one is a 409 revision_changed. Upgrade: read the Automation or Rule before changing it and send its `revision` in the request body of the update, Publish and Revert.
* **templates:** updating a Template on /api or through MCP requires the `revision` it was read with; an update without it is refused, and one with a stale revision is a 409 revision_changed.
* **identity:** Audit entries and accepted Invitations lose the email addresses they stored, and the client address and user agent of every Audit entry older than 90 days are cleared.
* **schema:** PostgreSQL 16 or later is required (SET NULL with a column list needs 15); `sphericon doctor` fails below 16.
* **email:** the lint code unknown_construct is removed from the site and external APIs and the MCP email_lint tool, and a stored body is no longer sanitized. Upgrade: nothing to do; bodies stored before keep their sanitized HTML.
* **logging:** SPHERICON_LOG_LEVEL and SPHERICON_LOG_FORMAT refuse an unknown value instead of falling back to info and json; the `warning` alias of the level is gone. Upgrade: Set SPHERICON_LOG_LEVEL to debug, info, warn or error (`warning` becomes `warn`) and SPHERICON_LOG_FORMAT to json or text, or leave them unset.
* the Second factor columns of users move to the new table second_factors. Upgrade: Run the migrations; every factor is copied before the columns are dropped.
* Confirm requires the enrollmentId returned with the pending secret. Upgrade: Run migrations, deploy the bundled frontend, and echo enrollmentId in API clients. Restart pending enrollment after upgrading.
* **workspaces:** the automation_evaluate_trigger and rule_evaluate_event jobs name their Workspace at workspaceId instead of workspace_id (ADR 0033: a renamed payload field waits for a Major). Upgrade: stop the previous release's workers before `sphericon migrate`; the migration rewrites the jobs that wait, and a worker of the previous release would read a rewritten job as no Workspace's.
* **events:** the domain-event outbox tables are dropped, the SPHERICON_OUTBOX_RETENTION_FLOOR_DAYS setting and the `sphericon events replay` command are gone, and the outbox_lag_seconds, outbox_dead_letters and watermill_* metrics are no longer exported. Upgrade: let the running instance drain its outbox (outbox_lag_seconds at 0, no dead letters) before upgrading, then run `sphericon migrate`; remove SPHERICON_OUTBOX_RETENTION_FLOOR_DAYS from the configuration; the event jobs are covered by the job queue alerts (river_queue_oldest_available_age_seconds, river_work_count).
* the staff surface's `POST /signup-items/{id}/archive` is gone, replaced by `DELETE /signup-items/{id}`, and a Sign-up item's `archivedAt` is now `discardedAt`. Deleted items are no longer listed and can no longer be changed.
* **sms:** sms channel on Twilio, with Confirmation required, E.164 and undelivered ([#1048](https://github.com/getsphericon/sphericon/issues/1048))

### Features

* account for every contract bound and have each owner check it ([#1503](https://github.com/getsphericon/sphericon/issues/1503)) ([c8ea318](https://github.com/getsphericon/sphericon/commit/c8ea318ce7baf49f9938f4c224bdb39c166f3b8c))
* **api:** a field error names the item of an array it fails in ([#1497](https://github.com/getsphericon/sphericon/issues/1497)) ([b55fbf5](https://github.com/getsphericon/sphericon/commit/b55fbf5620a1d264f604ccdd6d1cfa9cca66ca81))
* **api:** keep responses open beside closed request bodies ([#1488](https://github.com/getsphericon/sphericon/issues/1488)) ([cfc7972](https://github.com/getsphericon/sphericon/commit/cfc7972357a0c8a4e8a8b385bb3dcb068372a75f)), closes [#1485](https://github.com/getsphericon/sphericon/issues/1485)
* **api:** refuse a new import address at a domain that cannot receive mail ([#1283](https://github.com/getsphericon/sphericon/issues/1283)) ([07d8f35](https://github.com/getsphericon/sphericon/commit/07d8f359dbee79c3c56553283942b88b0ef747f6))
* **api:** refuse request body properties the contract does not declare ([#1486](https://github.com/getsphericon/sphericon/issues/1486)) ([a35dbf2](https://github.com/getsphericon/sphericon/commit/a35dbf27516a7a6dbcf197ee837b31935e808ce0))
* **api:** show every primary key as a public id sealed under the Instance's id key ([#1351](https://github.com/getsphericon/sphericon/issues/1351)) ([56dfdae](https://github.com/getsphericon/sphericon/commit/56dfdaed857333b289e4304b2e004dbfbb1fb38f))
* archive is not discard: Broadcasts, Automations and Segments are archived, the rest discarded ([#1075](https://github.com/getsphericon/sphericon/issues/1075)) ([587bd14](https://github.com/getsphericon/sphericon/commit/587bd147e7996415f35304b84a2846a7c4ce9750))
* arm marketing email only with a postal address (ADR 0156) ([#1489](https://github.com/getsphericon/sphericon/issues/1489)) ([a1d3097](https://github.com/getsphericon/sphericon/commit/a1d3097387444a1d75dbf40b2a8585c9d0d75980))
* **automations:** an edit of an Automation or a Rule names the revision it was made on ([#1313](https://github.com/getsphericon/sphericon/issues/1313)) ([a96ba30](https://github.com/getsphericon/sphericon/commit/a96ba30a873965df85e25a6c7433c2b639d1bc00)), closes [#1302](https://github.com/getsphericon/sphericon/issues/1302)
* **brand-kit:** a save of the Brand kit names the revision it was made on ([#1320](https://github.com/getsphericon/sphericon/issues/1320)) ([d60080d](https://github.com/getsphericon/sphericon/commit/d60080ddb21aee73dee32d313f3ba1c6b0f5d4b1)), closes [#1304](https://github.com/getsphericon/sphericon/issues/1304)
* **broadcasts:** an edit, Send now and Schedule of a Broadcast name the revision they were made on ([#1316](https://github.com/getsphericon/sphericon/issues/1316)) ([0887b38](https://github.com/getsphericon/sphericon/commit/0887b38c5dc737620d084be360b039219a83a8d3)), closes [#1303](https://github.com/getsphericon/sphericon/issues/1303)
* check the domain tier's call contract with callshape (ADR 0167) ([#1510](https://github.com/getsphericon/sphericon/issues/1510)) ([00716cf](https://github.com/getsphericon/sphericon/commit/00716cf2e082b5a928c01148890482bb0f08980a))
* **consent:** apply consent observations in the order they occurred ([#1501](https://github.com/getsphericon/sphericon/issues/1501)) ([4258566](https://github.com/getsphericon/sphericon/commit/4258566da99d5f3a8987abce3d93def19dc2f194))
* **consent:** publish sms.unsubscribed and key a Telegram link's opt-out event by its opt-out ([#1236](https://github.com/getsphericon/sphericon/issues/1236)) ([890b06d](https://github.com/getsphericon/sphericon/commit/890b06de9c5cc2d95f623f883770f232d801163d))
* **console:** point a refused Automation Publish to the postal address ([#1493](https://github.com/getsphericon/sphericon/issues/1493)) ([6bb8358](https://github.com/getsphericon/sphericon/commit/6bb83585053fdce70c64adec9ea7ebe92d5bcdd3))
* **contacts:** an edit of a Contact names the revision it was made on ([#1317](https://github.com/getsphericon/sphericon/issues/1317)) ([fc7f89a](https://github.com/getsphericon/sphericon/commit/fc7f89af681c455ed510267d01519f6673c0c35b)), closes [#1303](https://github.com/getsphericon/sphericon/issues/1303)
* **db:** export database pool metrics through otelsql ([#1255](https://github.com/getsphericon/sphericon/issues/1255)) ([7d9dea4](https://github.com/getsphericon/sphericon/commit/7d9dea4352f82afaee1ad814212c951125ea42be))
* **db:** report who holds the migration lock while a migration waits for it ([#1373](https://github.com/getsphericon/sphericon/issues/1373)) ([246a122](https://github.com/getsphericon/sphericon/commit/246a122bf0333f3b818cec07afd5cbdde97adb3d)), closes [#1346](https://github.com/getsphericon/sphericon/issues/1346)
* **email:** store and send an email body as it was written (ADR 0118) ([#1288](https://github.com/getsphericon/sphericon/issues/1288)) ([c8df09d](https://github.com/getsphericon/sphericon/commit/c8df09dfaa3d048d7aa7146b5411217cfef3a92a))
* **ent:** an edit at a revision is one generated write, and a write that changes nothing writes nothing ([#1415](https://github.com/getsphericon/sphericon/issues/1415)) ([aca492a](https://github.com/getsphericon/sphericon/commit/aca492a74c6a287a66e1ec46a9ca46504da7aa90))
* **events:** deliver domain events as River jobs, one per consumer that wants them ([#1084](https://github.com/getsphericon/sphericon/issues/1084)) ([33e9a02](https://github.com/getsphericon/sphericon/commit/33e9a02ad56368e074315899307f4525d01789ec))
* **events:** inspect retained publication metadata ([#1239](https://github.com/getsphericon/sphericon/issues/1239)) ([7b9611d](https://github.com/getsphericon/sphericon/commit/7b9611dcbc6bc37bfbaa52e1f088eb28c41db81d))
* **events:** journal publications and replay report consumers ([#1234](https://github.com/getsphericon/sphericon/issues/1234)) ([7d4fda7](https://github.com/getsphericon/sphericon/commit/7d4fda780d848bdf8830cc8cc1f72678e22edf0a))
* **integrations:** an edit of an Integration names the revision it was made on ([#1322](https://github.com/getsphericon/sphericon/issues/1322)) ([108ee57](https://github.com/getsphericon/sphericon/commit/108ee57ebc13725114f272668ae3a040df2f7afb)), closes [#1304](https://github.com/getsphericon/sphericon/issues/1304)
* **integrations:** an SES Integration may name a configuration set ([#1535](https://github.com/getsphericon/sphericon/issues/1535)) ([664da35](https://github.com/getsphericon/sphericon/commit/664da3528153116aea8701c7678d864b363f1206)), closes [#1463](https://github.com/getsphericon/sphericon/issues/1463)
* **logging:** tag every context log line with request_id and correlation_id ([#1265](https://github.com/getsphericon/sphericon/issues/1265)) ([6fa40af](https://github.com/getsphericon/sphericon/commit/6fa40af843da1e8cc107028439b6867551e72dfb))
* name a Broadcast's audience and count its Recipients before Schedule (ADR 0149) ([#1509](https://github.com/getsphericon/sphericon/issues/1509)) ([cc26ae3](https://github.com/getsphericon/sphericon/commit/cc26ae3a2b28ad2dde39a3e0cc10ebb07d0a3f15))
* **schema:** give contact_tags the Workspace of its Contact and its Tag ([#1307](https://github.com/getsphericon/sphericon/issues/1307)) ([d382f5a](https://github.com/getsphericon/sphericon/commit/d382f5a006edaa1ab391144a751e32944817f057))
* **schema:** make every reference between Workspace rows a composite foreign key ([#1294](https://github.com/getsphericon/sphericon/issues/1294)) ([977687b](https://github.com/getsphericon/sphericon/commit/977687b0e1a0cb8f346027f983682648cd7a9fa1))
* **segments:** an edit of a Segment names the revision it was made on ([#1315](https://github.com/getsphericon/sphericon/issues/1315)) ([407295b](https://github.com/getsphericon/sphericon/commit/407295b5d329d3150d8b018f60dff72de034e8f8)), closes [#1303](https://github.com/getsphericon/sphericon/issues/1303)
* **sending:** fold old outbound messages into stored figures and delete them ([#1356](https://github.com/getsphericon/sphericon/issues/1356)) ([f987f6c](https://github.com/getsphericon/sphericon/commit/f987f6c22dc1ee23bab238149a1ad14c78d0e2f1))
* **signup-items:** record every change of the Sign-up items in the Instance audit log ([#1344](https://github.com/getsphericon/sphericon/issues/1344)) ([782042e](https://github.com/getsphericon/sphericon/commit/782042eb221a51b9401ced7fb2faf409624944cb))
* **sms:** sms channel on Twilio, with Confirmation required, E.164 and undelivered ([#1048](https://github.com/getsphericon/sphericon/issues/1048)) ([cbb430d](https://github.com/getsphericon/sphericon/commit/cbb430dc5f79e9c95a199e957433eecbc5751d72))
* **tags:** a Tag name is matched without regard to case ([#1342](https://github.com/getsphericon/sphericon/issues/1342)) ([6bf70d0](https://github.com/getsphericon/sphericon/commit/6bf70d0edabca5e7e45a4f9d1d779162d834685b))
* **templates:** an edit of a Template names the revision it was made on ([#1311](https://github.com/getsphericon/sphericon/issues/1311)) ([0e9546a](https://github.com/getsphericon/sphericon/commit/0e9546a8886e0fd14325cc6592cfb8224cf62a1a)), closes [#1301](https://github.com/getsphericon/sphericon/issues/1301)
* **tracker:** reset forgets the identity token and starts a new visitor ([#1495](https://github.com/getsphericon/sphericon/issues/1495)) ([248e205](https://github.com/getsphericon/sphericon/commit/248e205798259318debc5a386ee8238f8f79996a))
* **tracking:** an Identity token proves an Identify ([#1491](https://github.com/getsphericon/sphericon/issues/1491)) ([328185a](https://github.com/getsphericon/sphericon/commit/328185addefe6f83efb85b03cfb9b1b9dedac3a5))
* **typespec:** refuse a contract description that names the code behind it ([#1170](https://github.com/getsphericon/sphericon/issues/1170)) ([26df3cb](https://github.com/getsphericon/sphericon/commit/26df3cb8a8f4e0f15be5f86a6f36e89003e139e7))
* **upgradecheck:** keep lock waits that queue queries out of NO TRANSACTION migrations ([#1335](https://github.com/getsphericon/sphericon/issues/1335)) ([ec971fc](https://github.com/getsphericon/sphericon/commit/ec971fc81f1542435fa03686008469fdae4a535f))
* **webhooks:** an edit of a Custom field or a Webhook names the revision it was made on ([#1319](https://github.com/getsphericon/sphericon/issues/1319)) ([e226433](https://github.com/getsphericon/sphericon/commit/e2264332c2b0010be50072ae32ee9acd0ef22a66)), closes [#1304](https://github.com/getsphericon/sphericon/issues/1304)
* **webhook:** spread hook retries with ±10% jitter ([#1296](https://github.com/getsphericon/sphericon/issues/1296)) ([24e3dfb](https://github.com/getsphericon/sphericon/commit/24e3dfb2b030f4fc37715744afb228c9d89b901f))
* **workspaces:** a change of the Workspace's settings names the revision it was made on ([#1330](https://github.com/getsphericon/sphericon/issues/1330)) ([6be1911](https://github.com/getsphericon/sphericon/commit/6be19112254e37c296580a760f390a64a05afe0e)), closes [#1304](https://github.com/getsphericon/sphericon/issues/1304)


### Bug Fixes

* **a11y:** name the account menu button ([#1258](https://github.com/getsphericon/sphericon/issues/1258)) ([6fceb84](https://github.com/getsphericon/sphericon/commit/6fceb846d87d20ecd73f56108a93129b4e9b0182))
* **api:** list only operations as Service operations and read refusals as errors in tests ([#1150](https://github.com/getsphericon/sphericon/issues/1150)) ([3220681](https://github.com/getsphericon/sphericon/commit/3220681cf4c8571882ee9a2acd989cdb00332140))
* **auth:** take a slot of the address's mail budget on a verification resend ([#1374](https://github.com/getsphericon/sphericon/issues/1374)) ([88b77f9](https://github.com/getsphericon/sphericon/commit/88b77f9655450a56be55ea9c13642024999fd86b)), closes [#1298](https://github.com/getsphericon/sphericon/issues/1298)
* **automations:** let the builder's subtree read the app's i18next like the rest of the app ([#1276](https://github.com/getsphericon/sphericon/issues/1276)) ([d2d446e](https://github.com/getsphericon/sphericon/commit/d2d446e5bd4ed6e8e7bcb01ff25e0aaec32b7882))
* bind second-factor transitions to their enrollment ([#1231](https://github.com/getsphericon/sphericon/issues/1231)) ([13bc2c9](https://github.com/getsphericon/sphericon/commit/13bc2c904ea7666a81289e905bed0833e2a87927))
* close an Integration's window whose provider was deleted, and tidy two Go helpers after archive ([#1083](https://github.com/getsphericon/sphericon/issues/1083)) ([ca7303c](https://github.com/getsphericon/sphericon/commit/ca7303c79c68e4ef03b3df08de56cccaecdc1ba6))
* **consent:** store sms stamps by the number's hash and erase return stamps ([#1506](https://github.com/getsphericon/sphericon/issues/1506)) ([1754252](https://github.com/getsphericon/sphericon/commit/1754252b061306bbbedec590cf1dc5e8c1a1c7b7))
* **content:** a Liquid render is bounded by counts ([#1499](https://github.com/getsphericon/sphericon/issues/1499)) ([bf7c676](https://github.com/getsphericon/sphericon/commit/bf7c676e3b5ef0a23e854eea42375085fc0b18fb))
* **customfields:** check a retype's Live use and write it under the Workspace lock ([#1168](https://github.com/getsphericon/sphericon/issues/1168)) ([70f8f87](https://github.com/getsphericon/sphericon/commit/70f8f879063f0a70b711cba75d8426857a810532))
* **db:** bound a migration's lock wait and retry it ([#1333](https://github.com/getsphericon/sphericon/issues/1333)) ([9dd3e67](https://github.com/getsphericon/sphericon/commit/9dd3e67adfc3c2b4a13dfee1e614123a92a1c9ea))
* **db:** the tag_name_key migration keys existing Tags in Go and merges their case duplicates ([#1504](https://github.com/getsphericon/sphericon/issues/1504)) ([e313872](https://github.com/getsphericon/sphericon/commit/e313872b16d64d1ff27cbd1f7191a56e859c3024))
* declare each state field's form and write it only through the lifecycle primitives (ADR 0109) ([#1272](https://github.com/getsphericon/sphericon/issues/1272)) ([cdea039](https://github.com/getsphericon/sphericon/commit/cdea039b1f1f487d7fc9a3cb941d438200406c2a))
* deliver new Recovery codes to the security page, not through the modal that asked for them ([#1267](https://github.com/getsphericon/sphericon/issues/1267)) ([a89091a](https://github.com/getsphericon/sphericon/commit/a89091aaef1b27c849d006832e55f643439f77e4)), closes [#1246](https://github.com/getsphericon/sphericon/issues/1246)
* **deploy:** give the app 40 seconds to stop before compose or Kubernetes kills it ([#1484](https://github.com/getsphericon/sphericon/issues/1484)) ([bad858b](https://github.com/getsphericon/sphericon/commit/bad858bb5bfc5728cca146d3adf00fce54ff910f))
* **devdb:** accept any Postgres DSN in the database tasks ([#1309](https://github.com/getsphericon/sphericon/issues/1309)) ([1e503a7](https://github.com/getsphericon/sphericon/commit/1e503a7ff589d219a17260ae90f61057b0fad9d1))
* **dev:** stop the dns daemon in dev:down and worktrees:rm ([#1078](https://github.com/getsphericon/sphericon/issues/1078)) ([2a10a96](https://github.com/getsphericon/sphericon/commit/2a10a96d3abe9bb1f3ff295dc36635641f0a0db2))
* **editing:** a newer revision that changes nothing a form shows moves its base silently ([#1323](https://github.com/getsphericon/sphericon/issues/1323)) ([43ae857](https://github.com/getsphericon/sphericon/commit/43ae857a6f14e40410b758273e6c628da387b0aa)), closes [#1304](https://github.com/getsphericon/sphericon/issues/1304)
* **emaildoc:** hand an agent a copy of the allowed values ([db5bbd9](https://github.com/getsphericon/sphericon/commit/db5bbd90d0bddd1bdaa1de13188f4c3fc387057e))
* **email:** keep the body as written around a tracked link ([#1293](https://github.com/getsphericon/sphericon/issues/1293)) ([511930b](https://github.com/getsphericon/sphericon/commit/511930bdf405d4ec95a899e25616f499fae83ae5))
* **emailrender:** drop a hiding property's value it does not take ([#1284](https://github.com/getsphericon/sphericon/issues/1284)) ([45103e8](https://github.com/getsphericon/sphericon/commit/45103e8ad7b2d86362a2e765b8cf10893b697bdc))
* **emailrender:** parse inline styles with one CSS parser ([#1282](https://github.com/getsphericon/sphericon/issues/1282)) ([4ae2583](https://github.com/getsphericon/sphericon/commit/4ae2583032917945e2bec62d4c55fc0a6509f38e))
* **erasure:** clear the source id of every anonymized Event ([#1392](https://github.com/getsphericon/sphericon/issues/1392)) ([7602ada](https://github.com/getsphericon/sphericon/commit/7602ada62baba135f7c8c2c5f82890bf3df1acd7))
* **erasure:** purge only the event jobs of a Contact ([#1395](https://github.com/getsphericon/sphericon/issues/1395)) ([8012538](https://github.com/getsphericon/sphericon/commit/8012538d4c660a4b352390892a0a5ccd3d5a9ea5))
* **events:** date a message's unsubscribe by when it was observed ([#1393](https://github.com/getsphericon/sphericon/issues/1393)) ([dd811d8](https://github.com/getsphericon/sphericon/commit/dd811d836618d321c0525294e1a9c0d79beaa8da))
* **events:** end the receipts of external facts with the Event retention window ([#1341](https://github.com/getsphericon/sphericon/issues/1341)) ([1dc5b1c](https://github.com/getsphericon/sphericon/commit/1dc5b1c6380af007cb6b30303c39e8768a6e81a0))
* **events:** reference an Event's Broadcast and Automation with foreign keys ([#1336](https://github.com/getsphericon/sphericon/issues/1336)) ([56a07a9](https://github.com/getsphericon/sphericon/commit/56a07a9722748a2228a0dc2dd994fa53d2dc3dfe))
* **export:** store an Erasure's hashes sealed ([#1345](https://github.com/getsphericon/sphericon/issues/1345)) ([04ddb7f](https://github.com/getsphericon/sphericon/commit/04ddb7f048a22134d1fab478b9db1a12c93b0ad3))
* **fixtures:** clear user tombstones when the fixtures are reloaded ([#1306](https://github.com/getsphericon/sphericon/issues/1306)) ([6d1e02c](https://github.com/getsphericon/sphericon/commit/6d1e02c594f8b6f529ea487bbdbdadfe73754033))
* **fixtures:** the vanished Contact's visitor has no contact_id, and every fixture satisfies the foreign keys ([#1417](https://github.com/getsphericon/sphericon/issues/1417)) ([2c60553](https://github.com/getsphericon/sphericon/commit/2c60553a04725974efc89c93532928ea6bc92452))
* **forms:** show a server's field refusal under its field, through useSchemaForm ([#1257](https://github.com/getsphericon/sphericon/issues/1257)) ([c96a2cf](https://github.com/getsphericon/sphericon/commit/c96a2cf35c5ae730762ef00fa35bbd90a239906a))
* **identity:** an Invitation link proves no address, and an email change link dies with its sessions ([#1449](https://github.com/getsphericon/sphericon/issues/1449)) ([03ffaa6](https://github.com/getsphericon/sphericon/commit/03ffaa6802dea64b8c06f5e26992752ab649a12a))
* **identity:** keep no address or client of a person past need ([#1308](https://github.com/getsphericon/sphericon/issues/1308)) ([911e412](https://github.com/getsphericon/sphericon/commit/911e41299e8eb3d7e3c0cef09df851cc235bea3d))
* **identity:** the first proof of an address drops what was set up before it ([#1474](https://github.com/getsphericon/sphericon/issues/1474)) ([4f39489](https://github.com/getsphericon/sphericon/commit/4f39489f2a81a0967b00c9e88f9d4984e601a38f))
* **integrations:** save an Integration's credentials again from the app ([#1085](https://github.com/getsphericon/sphericon/issues/1085)) ([1523888](https://github.com/getsphericon/sphericon/commit/15238887d17c7b09b9a99d6700fdebbb8a991fe6)), closes [#1082](https://github.com/getsphericon/sphericon/issues/1082)
* **integrations:** saving the same Telegram bot token again lifts a refused hold ([#1079](https://github.com/getsphericon/sphericon/issues/1079)) ([4ce78bd](https://github.com/getsphericon/sphericon/commit/4ce78bd2688d959966373e2b28768585e8d2f6a2)), closes [#1077](https://github.com/getsphericon/sphericon/issues/1077)
* **jobs:** give river time to record interrupted jobs before the app stops waiting ([#1483](https://github.com/getsphericon/sphericon/issues/1483)) ([223e80c](https://github.com/getsphericon/sphericon/commit/223e80cda601e8da89df96ea3c387185538231b0)), closes [#1347](https://github.com/getsphericon/sphericon/issues/1347)
* **jobs:** queue each webhook delivery once when a dispatch is retried ([#1332](https://github.com/getsphericon/sphericon/issues/1332)) ([90cb0fa](https://github.com/getsphericon/sphericon/commit/90cb0fac82dc863599e408ba00e7acdad02a1b97))
* **joindomains:** clear a Join domain's verification only from the verification checked ([#1266](https://github.com/getsphericon/sphericon/issues/1266)) ([6f9c9c4](https://github.com/getsphericon/sphericon/commit/6f9c9c43ba4f40dd35ee2bee9c49f0bcaba35008))
* keep a Contact's email lower-cased in the database and state the Event facts in the schema ([#1107](https://github.com/getsphericon/sphericon/issues/1107)) ([11e033f](https://github.com/getsphericon/sphericon/commit/11e033f51b11ac9d7ecd43d839b94dac483d68ab))
* keep edits made while a resource's Save is pending, and serialize its draft and delivery actions ([#1280](https://github.com/getsphericon/sphericon/issues/1280)) ([ac7f5c2](https://github.com/getsphericon/sphericon/commit/ac7f5c29b12f6899ebbf70e19b81da789bbbc15e))
* **login:** let a superseded login attempt not touch the page ([#1268](https://github.com/getsphericon/sphericon/issues/1268)) ([0484247](https://github.com/getsphericon/sphericon/commit/0484247a612cc304cb778d155d10dfe67c89b079)), closes [#1247](https://github.com/getsphericon/sphericon/issues/1247)
* **mcp:** limit a Connection's Test send to its User and make webhooks:write a setup scope ([#1441](https://github.com/getsphericon/sphericon/issues/1441)) ([6e4b94d](https://github.com/getsphericon/sphericon/commit/6e4b94db45ef044a9a1b9e1e2d05fab78d8c2e37)), closes [#1425](https://github.com/getsphericon/sphericon/issues/1425)
* **mcp:** start the shipped prompts by naming the Workspace, not the token ([#1482](https://github.com/getsphericon/sphericon/issues/1482)) ([a428783](https://github.com/getsphericon/sphericon/commit/a428783e195918c1d78725d74971c9dd066558a5)), closes [#1426](https://github.com/getsphericon/sphericon/issues/1426)
* **messaging:** sign mail with relaxed DKIM through go-msgauth ([#1253](https://github.com/getsphericon/sphericon/issues/1253)) ([4cdb025](https://github.com/getsphericon/sphericon/commit/4cdb025b56e25f69cea304dbe4b573fbca898ee7)), closes [#1181](https://github.com/getsphericon/sphericon/issues/1181)
* model webhook health and ignore stale delivery results ([#1228](https://github.com/getsphericon/sphericon/issues/1228)) ([78b6232](https://github.com/getsphericon/sphericon/commit/78b623211015d76316b5bcbc17302df776981a7b))
* **outboundmessages:** declare an SMS message's final report in the schema ([#1270](https://github.com/getsphericon/sphericon/issues/1270)) ([53a614e](https://github.com/getsphericon/sphericon/commit/53a614e8eb2e3795decdfc6da381b2deab774975))
* **outbound:** refuse an Idempotency-Key repeated with a different request ([#1295](https://github.com/getsphericon/sphericon/issues/1295)) ([c58f3ff](https://github.com/getsphericon/sphericon/commit/c58f3ff48065f47dc6ee7c1be87e29f7c7fed92f))
* **passkeys:** take the User row first when a Passkey is removed ([#1383](https://github.com/getsphericon/sphericon/issues/1383)) ([1162e8a](https://github.com/getsphericon/sphericon/commit/1162e8ae4ee027c98533a62551e58f4aaec7b196))
* preserve automation editor save sessions ([#1240](https://github.com/getsphericon/sphericon/issues/1240)) ([8b5e10f](https://github.com/getsphericon/sphericon/commit/8b5e10f5c24047c72131bfd67ceb976572038535))
* read the Instance clock in Outbound send, step execution, automations and engagement stamps ([#1171](https://github.com/getsphericon/sphericon/issues/1171)) ([d4516a2](https://github.com/getsphericon/sphericon/commit/d4516a2e9d6a81682e5d2c9264675da4100234f9))
* **schema:** refuse a definition document that is no JSON ([#1337](https://github.com/getsphericon/sphericon/issues/1337)) ([7c5cf00](https://github.com/getsphericon/sphericon/commit/7c5cf00c6ce487039625581d4c1f835018e10bfa))
* send the Two-factor requirement's grace end and count every date through datetime.ts ([#1278](https://github.com/getsphericon/sphericon/issues/1278)) ([ec5b8bf](https://github.com/getsphericon/sphericon/commit/ec5b8bf5a9fa7e5815230770fbd6d1639bf05a1e))
* **server:** read a client address only behind a trusted proxy ([#1502](https://github.com/getsphericon/sphericon/issues/1502)) ([9bb3ad4](https://github.com/getsphericon/sphericon/commit/9bb3ad46a917d634d1b3a2c5f4a1fbca94fd979e))
* **ses:** defer throttling without SDK retries ([#1238](https://github.com/getsphericon/sphericon/issues/1238)) ([916a16e](https://github.com/getsphericon/sphericon/commit/916a16e4271ae486d69efb9f0df27ebe3d49461c)), closes [#1180](https://github.com/getsphericon/sphericon/issues/1180)
* **signupitems:** queue the writes that read the items' positions ([#1334](https://github.com/getsphericon/sphericon/issues/1334)) ([acbefae](https://github.com/getsphericon/sphericon/commit/acbefae3d61d52d3346b7ad173507af3a06ff92a))
* **staff:** refuse one Workspace's usage without the staff license ([#1115](https://github.com/getsphericon/sphericon/issues/1115)) ([e0eeb1f](https://github.com/getsphericon/sphericon/commit/e0eeb1fa3fe782101f544a9f98f40638416881da))
* **tasks:** scan the files git lists in check:osv, so it finds the lockfiles in a linked worktree ([#1277](https://github.com/getsphericon/sphericon/issues/1277)) ([c50bf7a](https://github.com/getsphericon/sphericon/commit/c50bf7af6936ffceffdf35bbcd0f42197c9b2b4c))
* **telegram:** consume consent observations before changing state ([#1242](https://github.com/getsphericon/sphericon/issues/1242)) ([82581af](https://github.com/getsphericon/sphericon/commit/82581afc6bd051f5655220d7fd3e887027d6c1c5))
* **telegramrender:** turn a carriage return reference into a newline ([#1411](https://github.com/getsphericon/sphericon/issues/1411)) ([3a14688](https://github.com/getsphericon/sphericon/commit/3a1468804c36edde0c52b4d7c900e6972b42fa98))
* **telegram:** send no reply_markup without buttons, record the provider against the real Bot API ([#1285](https://github.com/getsphericon/sphericon/issues/1285)) ([5773bb2](https://github.com/getsphericon/sphericon/commit/5773bb2f19c0f03af239e98860fa2af216509081))
* **testhelper:** read the metrics scrape with strings.Lines ([6eeea65](https://github.com/getsphericon/sphericon/commit/6eeea6590a20d9f816aeda2d72acdc334be65b81))
* **tracking-domains:** a blank host is refused by the contract, and the form shows refusals on its field ([#1340](https://github.com/getsphericon/sphericon/issues/1340)) ([669f433](https://github.com/getsphericon/sphericon/commit/669f43348283b574f286a92080c494b4bf9e960d))
* **tracking:** a Tracking domain is held by the Workspace its TXT record names ([#1494](https://github.com/getsphericon/sphericon/issues/1494)) ([e3995d1](https://github.com/getsphericon/sphericon/commit/e3995d1ac3c0b420ab29a7ca290ffaf4c07a44f3))
* **tracking:** an Identify through the collect key is a claim ([#1487](https://github.com/getsphericon/sphericon/issues/1487)) ([aa19c13](https://github.com/getsphericon/sphericon/commit/aa19c137c868a7171f1cd9ea173f8cb90f1053e3))
* **upgradecheck:** split a NO TRANSACTION migration's statements as Postgres reads them ([#1338](https://github.com/getsphericon/sphericon/issues/1338)) ([fd54b23](https://github.com/getsphericon/sphericon/commit/fd54b23d73191f0bf11e9b26b874b40947bde246))
* **usages:** count Contacts added at once in the contacts peak ([#1297](https://github.com/getsphericon/sphericon/issues/1297)) ([8823c54](https://github.com/getsphericon/sphericon/commit/8823c545a6ffbd6aa34ddc0161e22d75a451c7e8))
* **web:** type numbers in the Regional format and read the Audit log period in the User time zone ([#1273](https://github.com/getsphericon/sphericon/issues/1273)) ([7064a88](https://github.com/getsphericon/sphericon/commit/7064a889ccc455e6bf3aeaab42527eae28d34e58))
* **workspaces:** erase a deleted Workspace's queued jobs with its rows ([#1225](https://github.com/getsphericon/sphericon/issues/1225)) ([b50e726](https://github.com/getsphericon/sphericon/commit/b50e726f4d236ca472a972c3e14a45b68109b71b))


### Performance Improvements

* **emaildoc:** render emails without Prettier and keep the text part's blocks apart ([#1275](https://github.com/getsphericon/sphericon/issues/1275)) ([2d8f697](https://github.com/getsphericon/sphericon/commit/2d8f697d3f15cf48dd3b64b174b44261e67a4f58))
* **ent:** verify a scoped bulk create's references once per batch ([#1106](https://github.com/getsphericon/sphericon/issues/1106)) ([b5d081b](https://github.com/getsphericon/sphericon/commit/b5d081b4e223ba23ce96e777dc84e75b29f3c559))
* **events:** narrow the erasure purge of queued jobs to the Workspace ([#1442](https://github.com/getsphericon/sphericon/issues/1442)) ([19897c3](https://github.com/getsphericon/sphericon/commit/19897c391529891f4c69d2be27b663598c2822a4))
* index the report windows and read the confirmed opt-in flag once per Audience ([#1459](https://github.com/getsphericon/sphericon/issues/1459)) ([6821243](https://github.com/getsphericon/sphericon/commit/6821243d49b72d75c186d8b0cb70445e8fdf6564))
* **mcpserver:** project the OpenAPI document once per process ([#1396](https://github.com/getsphericon/sphericon/issues/1396)) ([5f6b314](https://github.com/getsphericon/sphericon/commit/5f6b3143567e12795fe8c54decffd0cbca3c31dd))
* **providerlimit:** deny a short bucket without a second UPDATE ([#1462](https://github.com/getsphericon/sphericon/issues/1462)) ([f16e449](https://github.com/getsphericon/sphericon/commit/f16e449732a829c160b151b33f1732976a4d9caf))


### Code Refactoring

* **config:** read the configuration from the process environment through one library ([#1490](https://github.com/getsphericon/sphericon/issues/1490)) ([02d2dfb](https://github.com/getsphericon/sphericon/commit/02d2dfb58aff3d41762fd666a8ddf53a9336dd3e))
* reach the core through checked operations and one-call drivers ([#1241](https://github.com/getsphericon/sphericon/issues/1241)) ([b318a63](https://github.com/getsphericon/sphericon/commit/b318a63ea183c687865c29e110708ade4ddd4fc9))
* **schema:** move job-written state into tables of its own ([#1530](https://github.com/getsphericon/sphericon/issues/1530)) ([839408f](https://github.com/getsphericon/sphericon/commit/839408f27ed373ad988440a1c72aaf5d76ee3962))
* **suspension:** the Send cap a Workspace starts with belongs to suspension ([#1386](https://github.com/getsphericon/sphericon/issues/1386)) ([cd08509](https://github.com/getsphericon/sphericon/commit/cd0850955fad512d8b6c07bbae75a6625afc3aff)), closes [#1358](https://github.com/getsphericon/sphericon/issues/1358)

## [0.6.0](https://github.com/getsphericon/sphericon/compare/v0.5.0...v0.6.0) (2026-11-04)


### ⚠ BREAKING CHANGES

* DATABASE_URL is now SPHERICON_DATABASE_URL, and its file sibling DATABASE_URL_FILE is SPHERICON_DATABASE_URL_FILE; the Helm chart's Secret and a compose setup carry the new key. Development and tooling variables are renamed too: TEST_DB_URL, E2E_DB_URL and DIFF_DB_URL are SPHERICON_TEST_DATABASE_URL, SPHERICON_E2E_DATABASE_URL and SPHERICON_DIFF_DATABASE_URL; APP_HOST, API_HOST, COLLECT_HOST, MAIL_HOST, DEMO_HOST, DB_NAMES, CADDY_HTTP_PORT, DEMO_COLLECT_URL, DEMO_COLLECT_KEY, DEMO_API_URL, DEMO_API_TOKEN, PR_TITLE, PR_BODY, PR_BODY_FILE, BASE, VERSION, FUZZTIME, GO_CACHE_LIMIT_GB, TEST_EMAIL_RENDERER and HOLD take the SPHERICON_ prefix (HOLD is SPHERICON_E2E_HOLD). Upgrade: before starting this release, rename DATABASE_URL to SPHERICON_DATABASE_URL (or DATABASE_URL_FILE to SPHERICON_DATABASE_URL_FILE) wherever the Instance's environment is set: the Helm values or Secret, the compose file, the systemd unit. The value stays the same.
* **rules:** the /site and /api Rules lose the archive and unarchive operations, the archived list filter and archivedAt, and UsedByKind loses firing; deleting a Rule that has fired now succeeds (it is discarded with its Firings kept) instead of answering 409, and a Rule archived before the upgrade counts as deleted. Upgrade: nothing to run on the instance; an integration that archived or restored Rules calls delete instead, and a client generated from the OpenAPI document drops those operations when it is regenerated.
* delete an Integration or a Sending domain for good, and put View history into the row menu ([#1055](https://github.com/getsphericon/sphericon/issues/1055))

### Features

* **automations:** search the list by name, keep one state and sort it by name or creation ([0ec8273](https://github.com/getsphericon/sphericon/commit/0ec8273226261c7d2caf65a21d3c2e0f79cc1c68))
* delete an Integration or a Sending domain for good, and put View history into the row menu ([#1055](https://github.com/getsphericon/sphericon/issues/1055)) ([400ef0c](https://github.com/getsphericon/sphericon/commit/400ef0cd220e73ac5123f3a9a28b7582da4bd764))
* **rules:** drop Rule archiving, Delete discards a Rule with Firings ([#1056](https://github.com/getsphericon/sphericon/issues/1056)) ([3d56348](https://github.com/getsphericon/sphericon/commit/3d56348a575dc1b58f55b6d6c3bf58f329d5da28))
* **rules:** read a deleted Rule by id with deletedAt and its Firings ([#1057](https://github.com/getsphericon/sphericon/issues/1057)) ([36013f5](https://github.com/getsphericon/sphericon/commit/36013f5a33a779304e216b8620c5d269b6c1e9cb))
* **web:** give a full-page list its page header and stop the load flash ([8fc266b](https://github.com/getsphericon/sphericon/commit/8fc266bbfd7454a6e0f46eb8a3db52c398811011))
* **web:** group the overview's attention items of one kind into one row ([#1050](https://github.com/getsphericon/sphericon/issues/1050)) ([bf1fe66](https://github.com/getsphericon/sphericon/commit/bf1fe665bb498ead251934e4820eaa33a027ed58))
* **web:** make the automations list the reference list of the design rules ([e6c93c1](https://github.com/getsphericon/sphericon/commit/e6c93c12f7d46e637b0e9ab4c848d95d39e6ee6d))
* **web:** move Activity to just above Settings in the workspace navbar ([4faf5fd](https://github.com/getsphericon/sphericon/commit/4faf5fd28de23432116382d1ba2a3b393dd3745f))
* **web:** open a status's details in a popover on its badge ([#1053](https://github.com/getsphericon/sphericon/issues/1053)) ([a50aed6](https://github.com/getsphericon/sphericon/commit/a50aed6e0dbaa36fd7960348c3f34be623ede36b))
* **web:** search the automations list, filter it by status and sort it by name or creation ([d4a15ff](https://github.com/getsphericon/sphericon/commit/d4a15ff203eb1f30a1799bc45817c6e130915964))


### Bug Fixes

* **fixtures:** subscribe the demo webhooks to events the system sends ([80ebcc9](https://github.com/getsphericon/sphericon/commit/80ebcc97a3f302cc300ad72fbe986a1262cbeaf8))
* **web:** center an empty list's or report's state on the page ([#1054](https://github.com/getsphericon/sphericon/issues/1054)) ([c940543](https://github.com/getsphericon/sphericon/commit/c940543050f215cb39ff943cebcbdb3fdee562da))
* **web:** read the profile's zone and Regional format from the cache without cancelling its load ([ebe0307](https://github.com/getsphericon/sphericon/commit/ebe03073102024eaa03465d73c75bd43bc15101d))
* **web:** size a link without a size of its own like the text around it ([#1051](https://github.com/getsphericon/sphericon/issues/1051)) ([86aabbd](https://github.com/getsphericon/sphericon/commit/86aabbda320350db7297cf077bdfcb4e1aa5b555))


### Code Refactoring

* prefix every environment variable of the app and its tooling with SPHERICON_ ([#1058](https://github.com/getsphericon/sphericon/issues/1058)) ([833a038](https://github.com/getsphericon/sphericon/commit/833a038b2b8cdfbf5e9b53ca5dae428ed1f175ab))

## [0.5.0](https://github.com/getsphericon/sphericon/compare/v0.4.0...v0.5.0) (2026-11-03)


### ⚠ BREAKING CHANGES

* **analytics:** the contact export's `broadcastRecipients[]` loses `openedAt` / `clickedAt`, and the `broadcast_recipients` table loses its `opened_at` / `clicked_at` columns.
* **telegram:** automation_versions.integration_id is dropped and each email step of a version carries its Integration as integrationId; the site and external contracts move integrationId from the version and its create and update inputs onto the step. Upgrade: run the migrations; every email step of a version that named an Integration gets it.
* **holds:** the OpenAPI schema BroadcastHoldReason of /site and /api is renamed HoldReason; its values are unchanged. Upgrade: nothing to do on the instance; a client generated from the OpenAPI document picks up the new name when it is regenerated.
* **contacts:** the external API's contact upsert replaces a core attribute it is given (first and last name, time zone, country, locale, birthday, city, avatar) instead of filling it only while the contact has none, and null clears it; a custom field may no longer take the key of one of them. Upgrade: nothing to run; an integration that relied on the upsert never overwriting these attributes stops sending them for contacts that already have them.

### Features

* a User chooses a Regional format for dates, times and numbers ([#1015](https://github.com/getsphericon/sphericon/issues/1015)) ([793a284](https://github.com/getsphericon/sphericon/commit/793a284818c6c70e5416ded55195ce0ecd2b1704))
* **analytics:** show each Sending domain's Complaint and Bounce rate from the core ([#1030](https://github.com/getsphericon/sphericon/issues/1030)) ([8ac2434](https://github.com/getsphericon/sphericon/commit/8ac2434102e833aaeefd98e177bf37a196170d9f))
* **analytics:** stamp a human open and click on the Outbound message, so engagement covers Automations ([#1027](https://github.com/getsphericon/sphericon/issues/1027)) ([deb3129](https://github.com/getsphericon/sphericon/commit/deb31292f00b69508b0ad4f5cc559510803d36b1)), closes [#941](https://github.com/getsphericon/sphericon/issues/941)
* **attention:** a scheduled Broadcast the Send cap will slow needs attention ([#980](https://github.com/getsphericon/sphericon/issues/980)) ([117fd97](https://github.com/getsphericon/sphericon/commit/117fd97f612f7df0b2e3c34dac4032ff53afe86a)), closes [#939](https://github.com/getsphericon/sphericon/issues/939)
* **attention:** an active Automation that cannot send needs attention ([#984](https://github.com/getsphericon/sphericon/issues/984)) ([4ec87be](https://github.com/getsphericon/sphericon/commit/4ec87bee1ec741bb2cbb0f366b8e99b33b838540))
* **audit:** show audit actions by their words, the code on hover ([#946](https://github.com/getsphericon/sphericon/issues/946)) ([426fef0](https://github.com/getsphericon/sphericon/commit/426fef05ff5285a97afeebd66d89daa04e071a32))
* **audit:** the audit action is a contract enum ([#961](https://github.com/getsphericon/sphericon/issues/961)) ([be577a2](https://github.com/getsphericon/sphericon/commit/be577a229b64f6557df8cecdd833658b70ee6a17))
* **broadcasts:** store when a Broadcast failed, and make its hold reason a contract enum ([#945](https://github.com/getsphericon/sphericon/issues/945)) ([250e2c3](https://github.com/getsphericon/sphericon/commit/250e2c321d74005757b30f12315f7cbf637d604b))
* **contacts:** country is a core attribute of a Contact ([214324a](https://github.com/getsphericon/sphericon/commit/214324af901161826fd9bfabbafd92dbadff4c9a))
* **contacts:** filter the list by Tag and country, and open a Tag's contacts from the Tags page ([5fc5817](https://github.com/getsphericon/sphericon/commit/5fc5817001b771c927070e08b165dcd2b7c6a8fb))
* **contacts:** locale, birthday, city and avatar are core attributes that Identify writes ([a64293e](https://github.com/getsphericon/sphericon/commit/a64293e0e1a884d1c30b43b6aec67438a824d5ff))
* **contacts:** one list of a Contact's attributes and custom fields on its page ([95f438f](https://github.com/getsphericon/sphericon/commit/95f438f3c4164974c58c0f0ec6a2776c40da22b4))
* **contacts:** show a Contact's attributes as label-value tables, not a grid of cards ([466f19d](https://github.com/getsphericon/sphericon/commit/466f19d60e71f0b3de39f25bd9233422b6471f2e))
* **contacts:** the list shows a Contact's name with its email under it, and its tags ([8c52706](https://github.com/getsphericon/sphericon/commit/8c527062de23ff9e7ac04a2f733f1a4b7e7532a7))
* **contacts:** the list shows when a Contact was added and the flag of its country ([dcf4723](https://github.com/getsphericon/sphericon/commit/dcf472318d4828aff11f2291bb12ea6ac72d8f61))
* **custom-fields:** a field becomes datetime by inference or by a person, and dates read in the Workspace zone ([#988](https://github.com/getsphericon/sphericon/issues/988)) ([ef16704](https://github.com/getsphericon/sphericon/commit/ef167048ef4e41f652361af7e701c57ed0dc2056)), closes [#817](https://github.com/getsphericon/sphericon/issues/817)
* **events:** feeds name the email an Event is about by the subject its message kept ([#1014](https://github.com/getsphericon/sphericon/issues/1014)) ([09efcba](https://github.com/getsphericon/sphericon/commit/09efcbabc30d27d0616596974e0467b1723dc2b9))
* **events:** record Tag, Custom field and Enrollment changes as System events ([#910](https://github.com/getsphericon/sphericon/issues/910)) ([a2b10e9](https://github.com/getsphericon/sphericon/commit/a2b10e9c21f86ec57473c38007089d9c3149cac7))
* **events:** the unsubscribe link names its email, so the feeds show its subject ([#1020](https://github.com/getsphericon/sphericon/issues/1020)) ([3499fd5](https://github.com/getsphericon/sphericon/commit/3499fd511676bc746ab758193a2fcf398b0b40e6))
* **i18n:** write the numbers inside strings in the User's Regional format ([#1033](https://github.com/getsphericon/sphericon/issues/1033)) ([d0575f6](https://github.com/getsphericon/sphericon/commit/d0575f66c551de534bb91f0686ceee3ffb592591))
* **overview:** compare each period figure with the previous period ([#982](https://github.com/getsphericon/sphericon/issues/982)) ([ad08585](https://github.com/getsphericon/sphericon/commit/ad085852ad3024daad091bb102742847c75298e2))
* **overview:** lead the Workspace overview with what needs attention ([#915](https://github.com/getsphericon/sphericon/issues/915)) ([bd73765](https://github.com/getsphericon/sphericon/commit/bd73765a8fa757835d780cbbb4905aa1bbd46adb))
* **sending-domains:** look up the published DMARC record and flag a domain that is not bulk-ready ([#979](https://github.com/getsphericon/sphericon/issues/979)) ([c546c19](https://github.com/getsphericon/sphericon/commit/c546c194ba80d7a6124034f563c7082880b9dac7)), closes [#937](https://github.com/getsphericon/sphericon/issues/937)
* **telegram:** telegram channel with the shared channel foundation ([#997](https://github.com/getsphericon/sphericon/issues/997)) ([c7bf3b2](https://github.com/getsphericon/sphericon/commit/c7bf3b27ec712cc6df427e39594a3397ba954b22))
* **ui:** a refresh button and the time of the last refresh in PagedTable ([#1016](https://github.com/getsphericon/sphericon/issues/1016)) ([0c78aa4](https://github.com/getsphericon/sphericon/commit/0c78aa4b700b7884e0da5b0d103fb05be9b3254a))
* **ui:** choose the delete confirmation by severity and name its consequence ([#1011](https://github.com/getsphericon/sphericon/issues/1011)) ([925e2da](https://github.com/getsphericon/sphericon/commit/925e2da1f2dc5711168727f9baf900a84edc6270))
* **ui:** empty states with a heading, one action and the count ([#1021](https://github.com/getsphericon/sphericon/issues/1021)) ([152beaf](https://github.com/getsphericon/sphericon/commit/152beaff73841de0ed114d8225e644ad10e8081d)), closes [#1001](https://github.com/getsphericon/sphericon/issues/1001)
* **ui:** useSchemaForm validates on blur, re-checks on change and focuses the first invalid field ([#1024](https://github.com/getsphericon/sphericon/issues/1024)) ([b8b0bec](https://github.com/getsphericon/sphericon/commit/b8b0bec2c61654ec25bae648b3ef3ea4077c5de5))


### Bug Fixes

* **analytics:** keep the report and the window when they change; no repeated error text ([#911](https://github.com/getsphericon/sphericon/issues/911)) ([e8f113a](https://github.com/getsphericon/sphericon/commit/e8f113a55c7941bcd2e9fb9e5a6f93698c4d2107))
* **automations:** a tag step and an Erasure lock the Contact before its Enrollment, as an exit does ([#947](https://github.com/getsphericon/sphericon/issues/947)) ([387a084](https://github.com/getsphericon/sphericon/commit/387a0847725ca234af499f5111630898c1c36e49))
* check a User's name on every path that names one ([#614](https://github.com/getsphericon/sphericon/issues/614)) ([9e3ddea](https://github.com/getsphericon/sphericon/commit/9e3ddea2fac4faec9d3079834a4de82a9f9b31d2))
* **jobs:** cancel a job the mail provider refuses instead of retrying it 25 times ([#1003](https://github.com/getsphericon/sphericon/issues/1003)) ([64dc977](https://github.com/getsphericon/sphericon/commit/64dc9779d380a0362a502967889527a58873bf52))
* **outbound:** the no_integration hold detail names no Channel ([91c1f19](https://github.com/getsphericon/sphericon/commit/91c1f19b7a73cc92bbe73f34904420ef40006823)), closes [#963](https://github.com/getsphericon/sphericon/issues/963)
* **telegram:** close the gaps left by the telegram channel ([#1005](https://github.com/getsphericon/sphericon/issues/1005)) ([a273c18](https://github.com/getsphericon/sphericon/commit/a273c18a1198cf1db04c359608efeee070c3007e))
* **test:** keep the RealDB baseline's lease for the life of the process ([#1019](https://github.com/getsphericon/sphericon/issues/1019)) ([903aa67](https://github.com/getsphericon/sphericon/commit/903aa67a7cb30787f93fbf04cec63ef51a021fa3))
* **test:** move the pointer back after every test so a hover cannot open a tooltip in the next one ([#1025](https://github.com/getsphericon/sphericon/issues/1025)) ([a71ee0e](https://github.com/getsphericon/sphericon/commit/a71ee0e50d81f5491eed76370df1e92ac9f151b2))
* **web:** an empty state shows an icon in a circle, not a bare line of text ([#912](https://github.com/getsphericon/sphericon/issues/912)) ([9484bd7](https://github.com/getsphericon/sphericon/commit/9484bd71f66e02acc636112b01ba400d945be7d0))


### Code Refactoring

* **holds:** a hold reason is HoldReason, not a Broadcast's ([#985](https://github.com/getsphericon/sphericon/issues/985)) ([e15514b](https://github.com/getsphericon/sphericon/commit/e15514bd40dfe8f1c539afc639974acffc5f8a78))

## [0.4.0](https://github.com/getsphericon/sphericon/compare/v0.3.5...v0.4.0) (2026-11-01)


### ⚠ BREAKING CHANGES

* **tracking:** the Sending domain resource on /site and /api no longer carries `trackingRecord`; the Tracking domain has its own operations (`/tracking-domains`), the Permission `tracking_domains:manage` and the scopes `tracking_domains:read` and `tracking_domains:write`. Upgrade: run `sphericon upgrade`; hosts verified as track.<sending domain> are logged as removed and not moved, so set the Tracking domain again on the Tracking settings page.
* **integrations:** the table send_limiters is renamed to provider_limiters. Upgrade: nothing to do; the migration renames the table in place and keeps its rows.
* **condition:** the performed and notPerformed operators and the "event:<action>" field of the rule leaf are gone from the /site and /api contracts, in favour of the "event" leaf. Upgrade: rewrite each stored or sent event condition as an "event" leaf (performed is atLeast 1, notPerformed is atMost 0, the day window moves to withinDays); a dev database reseeds with mise run db:seed.
* the `activate` action of Automations and Rules is replaced by `publish` on `/site`, `/api` and MCP, the scope `automations:activate` is renamed `automations:publish`, an Automation and a Rule carry their definition in `live` and `draft` versions instead of top-level fields, and the status `draft` of Automations and Rules is replaced by `inactive`. Upgrade: run `sphericon upgrade` from the previous release without skipping it; the same run moves stored tokens to the new scope and the definitions into versions before it drops the old fields, so swap the binary right after the migration. API clients call `publish` instead of `activate` and read the definition from `live` and `draft`.
* **config:** SPHERICON_SIGNUP_SURVEY, SPHERICON_REQUIRE_EMAIL_VERIFICATION, SPHERICON_TELEMETRY and SPHERICON_RELEASE_CHECK are gone; SPHERICON_MODE decides what they did. Upgrade: delete those variables from the environment. An Instance with no SPHERICON_MODE is selfhosted: it no longer requires email verification, asks no Sign-up survey and checks for releases. To stop the Telemetry report set DO_NOT_TRACK=1 or switch it off as the Owner in the app.

### Features

* a live Automation or Rule changes only by Publish, a scheduled Broadcast keeps its audience ([#775](https://github.com/getsphericon/sphericon/issues/775)) ([e0445f7](https://github.com/getsphericon/sphericon/commit/e0445f73970af12a08b3683926a6d735e670df42))
* **account:** a User time zone for the app's times and the User's mail (ADR 0068) ([#812](https://github.com/getsphericon/sphericon/issues/812)) ([3c73ac4](https://github.com/getsphericon/sphericon/commit/3c73ac427fd2ec7c82c01749e28227dd4fc2ba55))
* **account:** change the email and the password in modals ([136ccd8](https://github.com/getsphericon/sphericon/commit/136ccd85455a19624788ca24701a0da35e498b7f))
* **account:** delete the user from a modal with its inputs ([dded6b7](https://github.com/getsphericon/sphericon/commit/dded6b700f0335264a5c997e36e33ada014cbc00))
* **account:** manage the second factor and passkeys in modals ([44c2e80](https://github.com/getsphericon/sphericon/commit/44c2e804f5c77dd6e2e05aeabade2c544ccbd655))
* **account:** one Connect or Disconnect button per sign-in provider ([5a70e4e](https://github.com/getsphericon/sphericon/commit/5a70e4e0844011e9d44a9b4a426c9f4156300b06))
* **accounts:** sign-up follows the Instance Mode, closed after the first User on selfhosted ([#690](https://github.com/getsphericon/sphericon/issues/690)) ([b694182](https://github.com/getsphericon/sphericon/commit/b69418288492e4f49752edeff143ab594de8eca1))
* **analytics:** the reports open on the last 7 days ([#707](https://github.com/getsphericon/sphericon/issues/707)) ([9e0964b](https://github.com/getsphericon/sphericon/commit/9e0964bebb109c9458fa22994e339f4c5df7b0d8))
* **api:** contacts:export and suppressions:write scopes mirror their Permissions ([#778](https://github.com/getsphericon/sphericon/issues/778)) ([07f70b3](https://github.com/getsphericon/sphericon/commit/07f70b306c3cf883796afdd336da2b2b5bc6fd98))
* **api:** personal tokens, a member's own credential for the /api surface (ADR 0061) ([#797](https://github.com/getsphericon/sphericon/issues/797)) ([47e27f4](https://github.com/getsphericon/sphericon/commit/47e27f48137cbd0f1e244479babf27d92edee4a8))
* **audit:** filter the audit log by the values it holds; retention opens in a modal ([de9ca99](https://github.com/getsphericon/sphericon/commit/de9ca990192ba26555b7c71b881ca0cfc4e4012d))
* **audit:** the export sits beside the audit log page title ([d72bbaa](https://github.com/getsphericon/sphericon/commit/d72bbaa58d12b9377edaf675636152ef3051e598))
* **auth:** enter the authenticator code in one box per digit ([6d35cb1](https://github.com/getsphericon/sphericon/commit/6d35cb12e9c61861e40adff565d294730872f403))
* **automations:** edit http step headers as rows and dry-run its body ([#882](https://github.com/getsphericon/sphericon/issues/882)) ([8a934bd](https://github.com/getsphericon/sphericon/commit/8a934bd4246e7776b9ac8527384550ce2edd0681))
* **automations:** exit and goal events end an Enrollment early ([#810](https://github.com/getsphericon/sphericon/issues/810)) ([bec4c0a](https://github.com/getsphericon/sphericon/commit/bec4c0a60f09a41adb5768c9d0dab8e32389d321))
* **automations:** results over a period on the Automation report, on /site and /api ([#753](https://github.com/getsphericon/sphericon/issues/753)) ([#820](https://github.com/getsphericon/sphericon/issues/820)) ([6e52de7](https://github.com/getsphericon/sphericon/commit/6e52de75c9091315e8a9c8650f18fd4b25c9fb2e))
* **automations:** steps render the triggering Event's properties as `event` ([#814](https://github.com/getsphericon/sphericon/issues/814)) ([41e50fe](https://github.com/getsphericon/sphericon/commit/41e50fe0b6709da597a3ff5d6418018b60131295))
* **condition:** count an event leaf at least or at most N times within a window ([#798](https://github.com/getsphericon/sphericon/issues/798)) ([7568bf6](https://github.com/getsphericon/sphericon/commit/7568bf6bafe329718877939d5620b82c45483495))
* **condition:** number and date leaves for typed Custom fields and trigger properties ([#823](https://github.com/getsphericon/sphericon/issues/823)) ([ad6ce3e](https://github.com/getsphericon/sphericon/commit/ad6ce3edf1673bff3232f77058724863caa02823))
* **config:** an Instance runs in one Mode, selfhosted or saas ([#687](https://github.com/getsphericon/sphericon/issues/687)) ([4bdf80f](https://github.com/getsphericon/sphericon/commit/4bdf80f0d4ded5b2c37183173f54eeb7998db50f))
* **console:** validate console forms against the generated staff schemas ([#850](https://github.com/getsphericon/sphericon/issues/850)) ([6c6f5f6](https://github.com/getsphericon/sphericon/commit/6c6f5f61e5eabb28ef42fe765656ad60433d7ce7))
* **contacts:** show an initials avatar next to every contact ([df06aa6](https://github.com/getsphericon/sphericon/commit/df06aa63e6d95fa4792858b589e80780aba8f7b4))
* **contacts:** show the country flag next to a country custom field ([9593d9a](https://github.com/getsphericon/sphericon/commit/9593d9a14ff8abf9d04b09293d17b24dd8bdc735))
* declare access per operation in the contract and enforce it once (ADR 0061) ([#776](https://github.com/getsphericon/sphericon/issues/776)) ([aaa0d18](https://github.com/getsphericon/sphericon/commit/aaa0d181d4af76fa597c0008e49955021c41e274))
* **dev:** fill the Brightpath demo with every state and fix db:seed on a running stack ([#693](https://github.com/getsphericon/sphericon/issues/693)) ([4e37a46](https://github.com/getsphericon/sphericon/commit/4e37a469a47b9723b4e21e4be3232764ecfd8ae6))
* **dev:** open the running stack at a public URL through a Cloudflare Quick Tunnel ([b17a233](https://github.com/getsphericon/sphericon/commit/b17a2335969e0e001f729184cc7068d30c6fea59))
* **dev:** start on a database that is behind and run its migrations from the error page ([5fb27af](https://github.com/getsphericon/sphericon/commit/5fb27afbcdc8ab7dbd243ec9df3499fdf8805178))
* **dev:** two-factor sign-in for Brightpath's admin and member, course links on brightpath.localhost ([#712](https://github.com/getsphericon/sphericon/issues/712)) ([430fdc8](https://github.com/getsphericon/sphericon/commit/430fdc8489da4edb605740026dbb221881d622bf))
* **dev:** verify Sending domains in dev through a CoreDNS daemon ([#692](https://github.com/getsphericon/sphericon/issues/692)) ([cdd1e95](https://github.com/getsphericon/sphericon/commit/cdd1e950dd7f76cc2009457bd23cb90a80f354ae))
* **events:** show System events by name instead of their action ([#903](https://github.com/getsphericon/sphericon/issues/903)) ([38a4622](https://github.com/getsphericon/sphericon/commit/38a46220574060feb4cf024eeef429cb2be180c8))
* every access decision is a Permission, no code compares a Role (ADR 0061) ([#780](https://github.com/getsphericon/sphericon/issues/780)) ([82b25fe](https://github.com/getsphericon/sphericon/commit/82b25fee4e9109e840192aaabeed99256ebf3214))
* **frontend:** invalidate a mutation's own resource by its operation tag ([59294d1](https://github.com/getsphericon/sphericon/commit/59294d1b1520826991728dc4ee9a89c7aee7b2e0)), closes [#829](https://github.com/getsphericon/sphericon/issues/829)
* **integrations:** edit preset params in a form generated from the schema ([#883](https://github.com/getsphericon/sphericon/issues/883)) ([5590e3a](https://github.com/getsphericon/sphericon/commit/5590e3acde0b889de77ef33c2ec9cf77a571e58c))
* **integrations:** read the SES account's enforcement status and sandbox with its quota (ADR 0067) ([#821](https://github.com/getsphericon/sphericon/issues/821)) ([b98f38e](https://github.com/getsphericon/sphericon/commit/b98f38edb4b95131bc5403ce8fe329b2482dd381))
* **integrations:** set another provider as the workspace default from its row ([d0dcd21](https://github.com/getsphericon/sphericon/commit/d0dcd219a9fdc7493558d676afc0a7786a47b005))
* **integrations:** show and restore archived providers ([#880](https://github.com/getsphericon/sphericon/issues/880)) ([056fa32](https://github.com/getsphericon/sphericon/commit/056fa327966559d304212529ec8d27a450ce1cf5))
* **integrations:** the Provider limit, required for an SES-compatible service (ADR 0067) ([#815](https://github.com/getsphericon/sphericon/issues/815)) ([d1de8e3](https://github.com/getsphericon/sphericon/commit/d1de8e3ef1c698b0ebc99456ac8cf8f13b28f220))
* **jobs:** LISTEN for river jobs through a pgx listener, stop softly ([#860](https://github.com/getsphericon/sphericon/issues/860)) ([901da6d](https://github.com/getsphericon/sphericon/commit/901da6d1759778ed7ce95e0b76a339201581e5e1))
* **mcp:** ship a set-up-sending-domain prompt ([#682](https://github.com/getsphericon/sphericon/issues/682)) ([eb3166f](https://github.com/getsphericon/sphericon/commit/eb3166fcd3de2a294dc0683ce3ef3269c594a9c7))
* **oauth:** let a connector manage Sending domains and Integrations behind a second opt-in ([#686](https://github.com/getsphericon/sphericon/issues/686)) ([ead9f3e](https://github.com/getsphericon/sphericon/commit/ead9f3e918dabd3411751be3b47a4143027249d1))
* **orders:** an Order Completed names its currency, and the first one sets the Reporting currency ([#896](https://github.com/getsphericon/sphericon/issues/896)) ([036f905](https://github.com/getsphericon/sphericon/commit/036f90545f44975b59a75eebaa974c0aa550c6e5))
* **revenue:** order Events, attribution and revenue reports (ADR 0064) ([#727](https://github.com/getsphericon/sphericon/issues/727)) ([fb34db7](https://github.com/getsphericon/sphericon/commit/fb34db7d999ed54e0d98ab491c14c5d441b83735))
* **sendcap:** a per-Workspace Send cap a Staff member sets on a saas Instance ([#871](https://github.com/getsphericon/sphericon/issues/871)) ([ccfc913](https://github.com/getsphericon/sphericon/commit/ccfc91391c6a40dbcf00c973b0d11c158f3b5fc0))
* **sending-domains:** show and restore archived domains ([#881](https://github.com/getsphericon/sphericon/issues/881)) ([f90d841](https://github.com/getsphericon/sphericon/commit/f90d841fbab2f4f0c7a0b9dfd5eac9b1c2bb5d49))
* **setup:** simplify the Setup checklist to four steps ([#680](https://github.com/getsphericon/sphericon/issues/680)) ([80feba0](https://github.com/getsphericon/sphericon/commit/80feba0f15b2f3e147c7f5a5a4e4dd8688dc2dec)), closes [#673](https://github.com/getsphericon/sphericon/issues/673)
* sign-up items, Consent records and a Staff console on every Instance ([#754](https://github.com/getsphericon/sphericon/issues/754)) ([7c9d4df](https://github.com/getsphericon/sphericon/commit/7c9d4dfd4b459fb912d9da4c7c2ac8eed0ba5d0b))
* **staff:** serve the job queue UI to Staff members and keep job logs ([#861](https://github.com/getsphericon/sphericon/issues/861)) ([fc72716](https://github.com/getsphericon/sphericon/commit/fc727162af3c261198f16af47bb7adadd5751f01))
* **staff:** the Instance settings move to the Staff console ([#799](https://github.com/getsphericon/sphericon/issues/799)) ([5bf0680](https://github.com/getsphericon/sphericon/commit/5bf0680ad052f0bb46c87351c2a8ed2e770537b6)), closes [#697](https://github.com/getsphericon/sphericon/issues/697)
* **tracking:** a Tracking domain is the Workspace's own, not a Sending domain's (ADR 0071) ([#904](https://github.com/getsphericon/sphericon/issues/904)) ([f56ec3d](https://github.com/getsphericon/sphericon/commit/f56ec3dbb4f229e81d3abb4e31f1b8af5dd746d6))
* **typespec:** contract extensions are declared with typed decorators ([#825](https://github.com/getsphericon/sphericon/issues/825)) ([12d8e56](https://github.com/getsphericon/sphericon/commit/12d8e565f0c53b1dbb279f893d9a166adcd43fea))
* **web:** a broadcast chooses the Integration it sends through ([#720](https://github.com/getsphericon/sphericon/issues/720)) ([c443725](https://github.com/getsphericon/sphericon/commit/c44372563bf255fb0db7e394bae19a4a88b0facd))
* **web:** a calmer error page whose commands copy with a click ([b65f42b](https://github.com/getsphericon/sphericon/commit/b65f42b5a8515c4c7c93b1c8dc1dc5a73217a005))
* **web:** add a favicon based on the Sphericon mark ([#678](https://github.com/getsphericon/sphericon/issues/678)) ([0d36500](https://github.com/getsphericon/sphericon/commit/0d365001997dc6e0e54bc8e0da8116330caa6f84))
* **web:** archived records are a list view, and domains and providers are removed ([6ea4361](https://github.com/getsphericon/sphericon/commit/6ea4361fab17e0711d4d53a23f6b527623bc1c5d))
* **web:** hide the controls whose Permission the Role lacks (ADR 0061) ([#777](https://github.com/getsphericon/sphericon/issues/777)) ([54cd392](https://github.com/getsphericon/sphericon/commit/54cd3923ca58975fb708c679d300f4875b6eb05a))
* **web:** move the Suppression list to its own menu item ([#681](https://github.com/getsphericon/sphericon/issues/681)) ([0111115](https://github.com/getsphericon/sphericon/commit/0111115384749ae776f0e8bc045213ec845f965a))
* **web:** overview lists broadcasts and automations together under Recently created ([5567605](https://github.com/getsphericon/sphericon/commit/5567605b2c41368ffa5351370bf0796fb1bc3173))
* **web:** overview shows create shortcuts and recent broadcasts once setup is done ([e037ca3](https://github.com/getsphericon/sphericon/commit/e037ca378e37231d0081e587c26418e2c739a388))
* **web:** report browser errors to Sentry when SPHERICON_SENTRY_DSN is set ([#670](https://github.com/getsphericon/sphericon/issues/670)) ([a2b9709](https://github.com/getsphericon/sphericon/commit/a2b9709627f96dd929c85117134105c66e98e7bd))
* **web:** show Sending domain DNS records in a modal with a prompt to hand to an agent ([#674](https://github.com/getsphericon/sphericon/issues/674)) ([4a68dba](https://github.com/getsphericon/sphericon/commit/4a68dba9ea6d6f22c252213d51d4877d319462bf)), closes [#672](https://github.com/getsphericon/sphericon/issues/672)
* **web:** show what Sphericon is beside the sign-in, sign-up and password recovery forms ([#685](https://github.com/getsphericon/sphericon/issues/685)) ([bf9099d](https://github.com/getsphericon/sphericon/commit/bf9099d8e276b9c5e3c69bdc39731b6a64f76895))


### Bug Fixes

* **account:** the Security page is as wide as the Profile page ([2525466](https://github.com/getsphericon/sphericon/commit/25254664024077f72602d0e3cb33ada271e71bc3))
* **automations:** archiving deactivates an Automation, and Automation and Rule share one draft lifecycle ([#800](https://github.com/getsphericon/sphericon/issues/800)) ([e6657c6](https://github.com/getsphericon/sphericon/commit/e6657c6f51712c99014b2c3b289d6e23860ddef9)), closes [#785](https://github.com/getsphericon/sphericon/issues/785)
* **broadcasts:** one recipient job per recipient when a plan is retried ([560744a](https://github.com/getsphericon/sphericon/commit/560744aca15c115546e2328d17ca8c63a4dfb6e5)), closes [#842](https://github.com/getsphericon/sphericon/issues/842)
* **config:** keep the secret variables in one list so doctor redacts every one ([0a101f9](https://github.com/getsphericon/sphericon/commit/0a101f938428567a7c55a505ee4c123c2ae04a7c)), closes [#832](https://github.com/getsphericon/sphericon/issues/832)
* **dev:** db:generate applies migrations with goose before it diffs ([#789](https://github.com/getsphericon/sphericon/issues/789)) ([45a0980](https://github.com/getsphericon/sphericon/commit/45a09801b870da87a451cc945059d3651370a37c))
* **emaildoc:** start a runtime without the code block's languages and register them before one ([#747](https://github.com/getsphericon/sphericon/issues/747)) ([ba13751](https://github.com/getsphericon/sphericon/commit/ba1375133af888df347f8d622bba63e5f7c42b9c))
* **events:** preallocate the handlers and say why the dead-letter tests write rows ([6b64026](https://github.com/getsphericon/sphericon/commit/6b64026fe8cadc3254aa5db45448b18f5925dddb))
* **events:** retry a failing domain-event handler, then dead-letter the event ([2c4fa96](https://github.com/getsphericon/sphericon/commit/2c4fa965179a4b5972d5f78c2d94049f3c745dbb)), closes [#845](https://github.com/getsphericon/sphericon/issues/845)
* every operation with input declares its 400, the frontend suite runs on pull requests, and the nightly is green ([#873](https://github.com/getsphericon/sphericon/issues/873)) ([f49aa75](https://github.com/getsphericon/sphericon/commit/f49aa753cb4a3ff0b37f31a98132af7878f203b5))
* **identities:** linking a sign-in provider keeps the other sessions signed in ([745b765](https://github.com/getsphericon/sphericon/commit/745b765ab55c743c673baef23e595d1ba072ea23))
* **identities:** the disconnect button of a linked provider is neutral, not red ([03eb6cc](https://github.com/getsphericon/sphericon/commit/03eb6cc60d63284adf6d7cc961d8d99668e4eda3))
* **integrations:** one alert per Provider limit warning, none for a Test inbox ([#908](https://github.com/getsphericon/sphericon/issues/908)) ([793308a](https://github.com/getsphericon/sphericon/commit/793308a6005a682c83a6bb33ff313d20c56e159f))
* **integrations:** the Preset params form checks formats as well ([#902](https://github.com/getsphericon/sphericon/issues/902)) ([e8bc575](https://github.com/getsphericon/sphericon/commit/e8bc5757e5e9fca755d04c0e63ca790e6908565e))
* **jobs:** queue the listener test's welcome through mailjobs ([4f5980d](https://github.com/getsphericon/sphericon/commit/4f5980d7651bf180996936273e810833d0a2fbae))
* **mcp:** a tool call ends with the /mcp request that runs it ([#766](https://github.com/getsphericon/sphericon/issues/766)) ([8b644c6](https://github.com/getsphericon/sphericon/commit/8b644c6aada5b99488ace201cdb206f351739217))
* **migrations:** drop tracking_host_changes.domain before logging the removed hosts ([#906](https://github.com/getsphericon/sphericon/issues/906)) ([16683c1](https://github.com/getsphericon/sphericon/commit/16683c1316e2c210ba8a348c4641a9f6c2c8d403))
* **outbound:** a Broadcast Test send goes through the Broadcast's own Integration ([#694](https://github.com/getsphericon/sphericon/issues/694)) ([d2d4fd5](https://github.com/getsphericon/sphericon/commit/d2d4fd540cc27fe98339c754c74adebbb9fed0e1))
* **passkeys:** adding a passkey keeps the other sessions signed in ([a86d7b6](https://github.com/getsphericon/sphericon/commit/a86d7b62d506486aacd14e4952adfd8e1e7e2dab))
* **profile:** sign out everywhere is a neutral action, not a red one ([3783dbf](https://github.com/getsphericon/sphericon/commit/3783dbf83c51853b3a6e191f930ae19e65080545))
* **profile:** sign out everywhere is yellow, a caution rather than a deletion ([3be0fc7](https://github.com/getsphericon/sphericon/commit/3be0fc79be4ff9f1f57cc9f5ea30c79812cf0c4d))
* **settings:** toast after a member's Role changes and show a loader while it saves ([fb2d323](https://github.com/getsphericon/sphericon/commit/fb2d323074a3ef04216e2459c487f1110fb964db))
* **settings:** toast after removing a member, revoking an invitation and resetting 2FA ([60ce26e](https://github.com/getsphericon/sphericon/commit/60ce26ef23914ec1cb917d355618dc9945c68118))
* **testhelper:** report the close of a test job's pool instead of dropping it ([3e0abe0](https://github.com/getsphericon/sphericon/commit/3e0abe024b6f57172961b07cab2d94aa43ef4217))
* **web:** a navbar link on a phone swaps the page without the cross-fade ([4742991](https://github.com/getsphericon/sphericon/commit/47429910d6a2774fe4ac317f5c8d71db4befb7bc))
* **web:** move sign-in providers below the register form ([#679](https://github.com/getsphericon/sphericon/issues/679)) ([d103579](https://github.com/getsphericon/sphericon/commit/d10357961424c7deb95ad4278a811a3c43f7fd7f))
* **web:** move the sign-in providers below the form on the register page ([d103579](https://github.com/getsphericon/sphericon/commit/d10357961424c7deb95ad4278a811a3c43f7fd7f))
* **web:** quieter Setup checklist, Sending domain modal in tabs, Verify waits for the check ([d0c3ba8](https://github.com/getsphericon/sphericon/commit/d0c3ba8dc3b3eb1e53710b453f3228014e224307))
* **web:** setup checklist actions sit on the right and drop below when narrow ([49967c4](https://github.com/getsphericon/sphericon/commit/49967c4a80c7d0916e4aabfedb40dae70da893cd))
* **web:** setup checklist rows share one container grid so actions wrap together ([08340f3](https://github.com/getsphericon/sphericon/commit/08340f3a400591d94d89e69b9780597ad410dd7c))
* **web:** sign-in and sign-up pages no longer scroll on a phone ([2ea14fd](https://github.com/getsphericon/sphericon/commit/2ea14fdab42c17b55b40cb905f43a3e7d5a20e19))
* **web:** switching an archive view keeps the table and cross-fades its rows ([ebb50f0](https://github.com/getsphericon/sphericon/commit/ebb50f009ef0c4af2a43885e7482b8b8baab2525))
* **web:** the Workspace switcher fits a phone header and its list no longer clips ([831f20f](https://github.com/getsphericon/sphericon/commit/831f20fc0fdbe5f15b2d9f852716931c9e785c76))

## [0.3.5](https://github.com/getsphericon/sphericon/compare/v0.3.4...v0.3.5) (2026-10-27)


### Features

* **automations:** let an Automation name the Integration its email steps send through ([#667](https://github.com/getsphericon/sphericon/issues/667)) ([916c67c](https://github.com/getsphericon/sphericon/commit/916c67c791a3a8db148c9034e26ecbb3438e217f)), closes [#662](https://github.com/getsphericon/sphericon/issues/662)
* **email:** add SPHERICON_SYSTEM_EMAIL_REPLY_TO and accept a display name in SPHERICON_SYSTEM_EMAIL_FROM ([#666](https://github.com/getsphericon/sphericon/issues/666)) ([784ca4d](https://github.com/getsphericon/sphericon/commit/784ca4dd3e76e9a13a9a09fcb68b303a57f7f412))


### Bug Fixes

* **broadcasts:** send and pace a Broadcast through its own Integration ([e548e60](https://github.com/getsphericon/sphericon/commit/e548e6056e31e9a9b0293b23f443c1036e0c9d23)), closes [#661](https://github.com/getsphericon/sphericon/issues/661)
* make the test suite independent of the machine's time zone and personal .env ([#658](https://github.com/getsphericon/sphericon/issues/658)) ([16ba5b4](https://github.com/getsphericon/sphericon/commit/16ba5b419f8b8b77d4fc8781e7fca4d43e448829))


### Performance Improvements

* **credentials:** hash token secrets with SHA-256 and parse tokens by their exact length ([#660](https://github.com/getsphericon/sphericon/issues/660)) ([4834d78](https://github.com/getsphericon/sphericon/commit/4834d785c09853bd55bb349a2c77eab2f7c723d6))

## [0.3.4](https://github.com/getsphericon/sphericon/compare/v0.3.3...v0.3.4) (2026-10-26)


### Bug Fixes

* start the document renderer's runtime at boot, not on the first save ([6109285](https://github.com/getsphericon/sphericon/commit/61092851c1ed3eaf0ad49b063a84501a3db49eb9))

## [0.3.3](https://github.com/getsphericon/sphericon/compare/v0.3.2...v0.3.3) (2026-10-26)


### Features

* log every request and the reason a request was refused ([f133d3f](https://github.com/getsphericon/sphericon/commit/f133d3fb4d08e2138c6ad29a03e48a3ea9f82c8f))
* pick a Broadcast's From from the verified Sending domains ([40e6e99](https://github.com/getsphericon/sphericon/commit/40e6e990594b4480aec69e16ec55afc92840f1bf)), closes [#656](https://github.com/getsphericon/sphericon/issues/656)


### Bug Fixes

* center the create workspace page ([55d9c7f](https://github.com/getsphericon/sphericon/commit/55d9c7ffd151a0878bfa80c0be34c4702135335c))
* commit the mise lock sidecar of scip-typescript ([ceb1a49](https://github.com/getsphericon/sphericon/commit/ceb1a496bb969ca1444972cb9734cc22aec9c301))

## [0.3.2](https://github.com/getsphericon/sphericon/compare/v0.3.1...v0.3.2) (2026-10-25)


### Features

* a Test inbox provider keeps what it is sent as Captured messages ([d9dab34](https://github.com/getsphericon/sphericon/commit/d9dab3476ed844823934e52fb64b8a488745166a))
* add a Setup checklist step that creates a Test inbox without making it the default ([0f6c664](https://github.com/getsphericon/sphericon/commit/0f6c6643bd9fe1e59f3eea5e4c5835f59da1005b))
* bound the Test inbox to 200 a day, 7 days and 200 kept ([64116e4](https://github.com/getsphericon/sphericon/commit/64116e42fbb9812fcc63f34deafcdafd887b2896))
* capture a Test send through a Test inbox instead of the System sender ([44dfd52](https://github.com/getsphericon/sphericon/commit/44dfd528f93a1027cdeb2b0ca265b332009df51f))
* **erasure:** erase Captured messages with a Contact's address ([b054673](https://github.com/getsphericon/sphericon/commit/b054673d17dcd3c4ebc7b8782357adad7a45addf))
* read, delete one and delete all Captured messages in the site and external API ([0450067](https://github.com/getsphericon/sphericon/commit/04500678062efd7a40b56d13446db2db328e377b))
* say "captured, not delivered" on every report of a send through a Test inbox ([e74a5c8](https://github.com/getsphericon/sphericon/commit/e74a5c85b9de2542a48295b7d20f55e1e485cd1c))
* serve the first-party tracker on a Tracking domain and pick its host in the snippet ([df6838b](https://github.com/getsphericon/sphericon/commit/df6838b5ad867515d8033db7d245fb01fb5a4976))
* **ui:** build the tracking snippet on the tracker's own origin and link the SDKs and the guide ([d3d8c6e](https://github.com/getsphericon/sphericon/commit/d3d8c6e85275fbb1f642a4ba63d91fbea07f4607))
* **ui:** choose the Test inbox and read its Captured messages ([77269aa](https://github.com/getsphericon/sphericon/commit/77269aa0a38e0c83972f179a92e240d548d5028c))
* **ui:** move the analytics reports menu into the workspace sidebar ([e221298](https://github.com/getsphericon/sphericon/commit/e2212984adc026e2848fb26a151507f9477085f8))


### Bug Fixes

* **ee:** replace the embedded license public key ([8f36872](https://github.com/getsphericon/sphericon/commit/8f36872adca055772c5e3b4708223ff648318378))
* follow the confirmation hook rename, type the Origin surface, cover the Test inbox scenarios ([1ab4d7a](https://github.com/getsphericon/sphericon/commit/1ab4d7a2bc0e7916ae313dff6480ba3dc942a8d7))
* **i18n:** add a Passkey instead of register it, and sign up in the verify error ([701ac22](https://github.com/getsphericon/sphericon/commit/701ac2259551d55a49b995d22742d33c9661778e))
* **ui:** ask for the Sending domains with the page size the other forms use ([85aea49](https://github.com/getsphericon/sphericon/commit/85aea49910e720625a54271d489afd183546220d))
* **ui:** fit the header, setup checklist and analytics layout on phones ([e05d165](https://github.com/getsphericon/sphericon/commit/e05d165182bf45a94a3b19bd2d3345fe77474295))
* **ui:** hide the telemetry notice while the environment keeps the report off ([490d43e](https://github.com/getsphericon/sphericon/commit/490d43e061051703e2aa8b95cbacaa42ce7bb44d))
* **ui:** keep analytics subpages within the screen on phones ([b16399e](https://github.com/getsphericon/sphericon/commit/b16399eef9c2b0708fbf2ec7942d5a4c4958a08c))
* **ui:** keep the header and the automation builder bar usable on narrow screens ([b780df8](https://github.com/getsphericon/sphericon/commit/b780df80901c5d9babe5d75766faf49ec27ed9dc))
* **ui:** say sign up instead of register in the sign-up page and the mail ([6e8d8bb](https://github.com/getsphericon/sphericon/commit/6e8d8bb58d91586492464606a779a34a3174f079))
* **ui:** send a signed-in visitor from the login and register pages to the app ([a0a4f40](https://github.com/getsphericon/sphericon/commit/a0a4f4068c321747507ff4b1c837ace4c4057f3d))

## [0.3.1](https://github.com/getsphericon/sphericon/compare/v0.3.0...v0.3.1) (2026-10-25)


### Bug Fixes

* centre the sign-in and standalone pages inside a Container ([db9166e](https://github.com/getsphericon/sphericon/commit/db9166e3106d5fcf38da1474fb14b99deb35e793))
* **dev:** drop a worktree's databases when it is removed ([ed8aa9b](https://github.com/getsphericon/sphericon/commit/ed8aa9bc9750dc3ffdf9dd8fddbf593db798402e))
* **dev:** make db:up show why the db daemon did not start ([7626540](https://github.com/getsphericon/sphericon/commit/762654049272fed7f8db01a98e35247dc15460ba))
* **dev:** run the daily worktrees:gc only from the primary checkout ([3604d72](https://github.com/getsphericon/sphericon/commit/3604d723797131fb3205a1ac6dcc5404c6cea960))

## [0.3.0](https://github.com/getsphericon/sphericon/compare/v0.2.0...v0.3.0) (2026-10-24)


### ⚠ BREAKING CHANGES

* the site API's Broadcast resource no longer has `bodyText`, and the `broadcasts` table no longer has `body_text`.
* the Segment field `definition` is `condition` in the site and external APIs, and the segments.definition column is renamed to segments.condition. Upgrade: run the migrations (sphericon migrate); API clients send and read `condition` instead of `definition` on Segments and their preview.

### Features

* a Rule applies and removes Tags on an Event (tracer bullet, ADR 0054) ([73991d1](https://github.com/getsphericon/sphericon/commit/73991d11345e052c9e5899ff7ef638bb8379393d))
* a Rule can call a URL when it fires (HTTP Action, ADR 0054) ([f7d954c](https://github.com/getsphericon/sphericon/commit/f7d954c0001f2177e43c93aeaa3061608d226daa))
* a Rule enrolls a Contact in an Automation (ADR 0054) ([efe6bb3](https://github.com/getsphericon/sphericon/commit/efe6bb34514c19030e550bc91ddc6507816bba96))
* add the Rules UI with list, editor and Firings ([#598](https://github.com/getsphericon/sphericon/issues/598)) ([40ff2e0](https://github.com/getsphericon/sphericon/commit/40ff2e0ece984d92226365b54f3f2b04356afc92))
* add Workflows and Website groups to the sidebar ([d8733cf](https://github.com/getsphericon/sphericon/commit/d8733cf5910d5666e12d816b813b9e5feffab1e9))
* an opt-in Sign-up survey asked once after first sign-in (ADR 0055) ([2f5c5d5](https://github.com/getsphericon/sphericon/commit/2f5c5d504dcdb2c55554efde25aa6ce1845f5a90)), closes [#562](https://github.com/getsphericon/sphericon/issues/562) [#563](https://github.com/getsphericon/sphericon/issues/563) [#564](https://github.com/getsphericon/sphericon/issues/564) [#565](https://github.com/getsphericon/sphericon/issues/565) [#566](https://github.com/getsphericon/sphericon/issues/566) [#567](https://github.com/getsphericon/sphericon/issues/567)
* analytics section with reports in the Workspace time zone ([#627](https://github.com/getsphericon/sphericon/issues/627)) ([140bf60](https://github.com/getsphericon/sphericon/commit/140bf60356f2a6c61f086777e5ff6ffdef3e02d6))
* archive, purge and limit Rules; Firings expire with the analytical window (ADR 0054) ([4fbfbba](https://github.com/getsphericon/sphericon/commit/4fbfbba5a778382d5d85e697174797358fb63f94))
* archive, restore and delete Rules in the UI ([5441e81](https://github.com/getsphericon/sphericon/commit/5441e81ffb1e4cff75e4e198d5aa78fb63945b81))
* check passwords and account addresses beyond the contract ([#612](https://github.com/getsphericon/sphericon/issues/612)) ([72322d1](https://github.com/getsphericon/sphericon/commit/72322d1f05d9febcb84d2df5e32b7efa3240e0c4))
* derive the marketing text part from the final HTML of a send ([c2574c6](https://github.com/getsphericon/sphericon/commit/c2574c692cfe0c32cc5e42ceee7e522962307a54)), closes [#617](https://github.com/getsphericon/sphericon/issues/617)
* dev Workspace and live demo storefront on brightpath.localhost ([#609](https://github.com/getsphericon/sphericon/issues/609)) ([bd52b64](https://github.com/getsphericon/sphericon/commit/bd52b6409f97cd04dcf0a3209ac2273ccc50e003))
* dry-run a Rule on a stored Event ([#603](https://github.com/getsphericon/sphericon/issues/603)) ([6936510](https://github.com/getsphericon/sphericon/commit/6936510f490ff386cb20f6cfba837feb7f60ab73))
* move leaving a workspace into the danger zone and calm the buttons ([60ca144](https://github.com/getsphericon/sphericon/commit/60ca144cd7a4fc41ea351f72efd21bfb1a4ab431))
* rename API keys, compact Developers settings page ([c2e3fc9](https://github.com/getsphericon/sphericon/commit/c2e3fc90e4ce06b93f9a2d8a0cad6cea42c21d4b))
* show skeletons instead of spinners while pages and lists load ([8ec36d7](https://github.com/getsphericon/sphericon/commit/8ec36d70e34038a38594632c2084e728a6b70fdf))
* test the triggering Event's properties in a Rule's Condition ([#602](https://github.com/getsphericon/sphericon/issues/602)) ([244b50a](https://github.com/getsphericon/sphericon/commit/244b50a01860e596d0c5633c401acc075bbf3492))
* track every email event for every send (ADR 0053) ([5e61e1f](https://github.com/getsphericon/sphericon/commit/5e61e1f53d1bb234314f6efae03c51fc4837e3df))


### Bug Fixes

* a dry run says a machine Event never fires a Rule ([369061a](https://github.com/getsphericon/sphericon/commit/369061abe712f6c702f985da011f4dafa901ee9d))
* a machine open or click triggers no Rule ([30a10ae](https://github.com/getsphericon/sphericon/commit/30a10aee73393691cce6c408b72077b04da885d2))
* an HTTP step and a Rule's HTTP Action fail at once on a 4xx ([2a14157](https://github.com/getsphericon/sphericon/commit/2a14157abf9864f922c648d0e73d83f32c6c3bb7))
* archive a Rule in one guarded write that locks the row ([c7cff7c](https://github.com/getsphericon/sphericon/commit/c7cff7c022e5bd04a253311066481fdc21464da4))
* call the sign-in test helpers with their current signatures in the survey tests ([75b089a](https://github.com/getsphericon/sphericon/commit/75b089abd2b4a26109618c83e1c22fd7fb08c799))
* derive the text part in one step and hide more than display:none ([8bbabef](https://github.com/getsphericon/sphericon/commit/8bbabefbe98baf67ee47cefdc976432881761a02)), closes [#616](https://github.com/getsphericon/sphericon/issues/616) [#617](https://github.com/getsphericon/sphericon/issues/617) [#618](https://github.com/getsphericon/sphericon/issues/618)
* enroll a Contact and queue its first step in one transaction ([ddb86ec](https://github.com/getsphericon/sphericon/commit/ddb86ece45d39deede3f58bd0c7a7509f9115ee3))
* have the server quote database names and quote them in the log ([7a39dfa](https://github.com/getsphericon/sphericon/commit/7a39dfa06b58f23ef21c0d559b46e9d132d1ed31))
* index rule_firings by workspace_id for its foreign key ([b5dfc47](https://github.com/getsphericon/sphericon/commit/b5dfc475c8cf733a991d5499101d119c24196a53)), closes [#595](https://github.com/getsphericon/sphericon/issues/595) [#596](https://github.com/getsphericon/sphericon/issues/596) [#597](https://github.com/getsphericon/sphericon/issues/597) [#598](https://github.com/getsphericon/sphericon/issues/598) [#599](https://github.com/getsphericon/sphericon/issues/599) [#600](https://github.com/getsphericon/sphericon/issues/600) [#601](https://github.com/getsphericon/sphericon/issues/601) [#602](https://github.com/getsphericon/sphericon/issues/602) [#603](https://github.com/getsphericon/sphericon/issues/603)
* keep the backfill flag on the stored Event so a dry run tells history from a live Event ([68dab50](https://github.com/getsphericon/sphericon/commit/68dab507c5d8d9b99b69b364d8652778b2a52d17))
* log a Rule's stored actions or results that cannot be decoded ([7422502](https://github.com/getsphericon/sphericon/commit/7422502b000299d203b8672e1df8490571c68532))
* log the lost lookups and the table that cannot load, keep the text part's visible body ([e29e05c](https://github.com/getsphericon/sphericon/commit/e29e05c4f222c47564ac60fa128864365e127f49))
* refuse a blank Broadcast name in the Broadcasts module on every surface ([9e8b48f](https://github.com/getsphericon/sphericon/commit/9e8b48fa933e9c6e6c0e9c8bbd7745b83510dbcc)), closes [#630](https://github.com/getsphericon/sphericon/issues/630)
* refuse a whitespace-only Template name in the Templates module ([8de1d95](https://github.com/getsphericon/sphericon/commit/8de1d951e7d4339008b1f1b650a2619667874932))
* refuse deleting an Automation that sent mail, and expose enroll_automation in /api ([e9c1d9e](https://github.com/getsphericon/sphericon/commit/e9c1d9ecb1b0aafd5a3c9a32c5bed2ad5187673f))
* retry a Rule's HTTP call as an HTTP step does, on a job of its own ([848b5e9](https://github.com/getsphericon/sphericon/commit/848b5e988264003ff68f3abc0b4e632db15acc3a))
* retry a send whose tracking host lookup failed instead of failing it for good ([2010e5b](https://github.com/getsphericon/sphericon/commit/2010e5b8fee067ca81b19ee15c33317e8c61f25c))
* return to the requested page after login, neutral Sign out, document the white editor sheet ([e65422a](https://github.com/getsphericon/sphericon/commit/e65422af3c4cbb3c712a04ccb38f904edb43aa7d))
* show a Rule the same bounded Event properties in Condition, Firing and dry run ([165a0e6](https://github.com/getsphericon/sphericon/commit/165a0e6efd7afc91394e51c0ec6fe942b84b7f6d))
* stop full page reloads in the dev server and lint for the causes ([a2df4f8](https://github.com/getsphericon/sphericon/commit/a2df4f8c8b728d6b85e62ce32adbb2a21146c21b))
* stop swallowing errors, and log the ones nobody can act on ([1fae86f](https://github.com/getsphericon/sphericon/commit/1fae86feae8d137a47fbd3e6c89f8e1130ef5b4b))
* store account addresses lower-cased so one address is one account ([#613](https://github.com/getsphericon/sphericon/issues/613)) ([e1acc6d](https://github.com/getsphericon/sphericon/commit/e1acc6d1b961c18d7cda64247672e58b28d2e808))
* **testhelper:** take pgtestdb's template lock on the shared test database ([c93bd69](https://github.com/getsphericon/sphericon/commit/c93bd69acf6d96a41e0d10de6e012fa67314651f)), closes [#615](https://github.com/getsphericon/sphericon/issues/615)


### Code Refactoring

* drop the Broadcast body_text column and the bodyText field of its resource ([e02122a](https://github.com/getsphericon/sphericon/commit/e02122a44f9b73ee52c1dc76951e10b6950bce4c))
* name the Segment's rule tree a shared Condition ([d564770](https://github.com/getsphericon/sphericon/commit/d564770bb8d71fe3ec91fc63010aec239ba3099e))

## [0.2.0](https://github.com/getsphericon/sphericon/compare/v0.1.2...v0.2.0) (2026-10-21)

### ⚠ BREAKING CHANGES

- SPHERICON_PGX_MAX_CONNS is renamed SPHERICON_RIVER_DB_MAX_CONNS.
- **workspaces:** the Workspace field deletedAt is discardedAt in the site, staff and service APIs. Upgrade: update any client of the Workspace delete, deleted-workspaces list or workspace feed that reads deletedAt to read discardedAt.
- workspaces.deleted_at is renamed discarded_at, and DELETE on a sent or failed Broadcast now answers 422 (archive it instead).
- **automations:** automations.definition is dropped; an Automation's steps live in automation_versions. Upgrade: run `sphericon migrate`; the drop refuses to run while an Automation has no version. Start the server and let the river job backfill_automation_versions finish (it logs "automation versions backfilled"), then migrate again. A development database can be rebuilt with `mise run db:reset`.
- enum columns get CHECK constraints and telemetry_enabled is NOT NULL (true)
- prefix-redundant indexes are dropped, unique indexes lead with workspace_id
- a Broadcast recipient no longer stores status, sent_at, error or outbound_message_id, and a Broadcast no longer stores recipients_total, sent_count, opened_count, clicked_count, unsubscribed_count, failed_count or skipped_count; the contact export's broadcast recipient drops status, error and sentAt (its outbound messages carry them) and gains unsubscribedAt. The migration refuses to run while a decided recipient has no outbound message. Upgrade: run `sphericon migrate`. If it stops with "broadcast_recipients decided without an outbound message", upgrade through the previous release first (it records one message per recipient) and migrate again; a development database can be rebuilt with `mise run db:reset`.
- create, rename and delete Workspaces; address them by id, not slug ([#426](https://github.com/getsphericon/sphericon/issues/426))
- the ru and es locales are gone; SPHERICON_APP_LOCALE accepts only en.
- the Workspace ingest key and the `/hooks/{key}/{provider}` URL are removed. Upgrade: open each Integration, copy its new hook URL (`hookUrl`) and paste it into the provider (for SES, the SNS subscription), replacing the old Workspace-wide URL.

### Features

- a Test send from the System sender while a Workspace has no verified Sending domain ([334c7de](https://github.com/getsphericon/sphericon/commit/334c7de500c7bffeb143807735b7111244835e3f))
- a User leaves a Workspace themself (adr 0050) ([808d75b](https://github.com/getsphericon/sphericon/commit/808d75b0961fbcf6b2c8eafad25c4e9f05f0aa68)), closes [#510](https://github.com/getsphericon/sphericon/issues/510)
- a User with a password deletes themself (adr 0050) ([42b9507](https://github.com/getsphericon/sphericon/commit/42b9507c688491982f2163343b276a41764ec517)), closes [#511](https://github.com/getsphericon/sphericon/issues/511)
- a User with no password deletes themself through a mailed link (adr 0050) ([08b6a92](https://github.com/getsphericon/sphericon/commit/08b6a92d9054d3d2fa57eaef4a88f8c5e30d4807)), closes [#512](https://github.com/getsphericon/sphericon/issues/512)
- **accounts:** invitation for a Verified User requires their session (ADR 0030) ([d51cbfd](https://github.com/getsphericon/sphericon/commit/d51cbfd46eea5d3af2b4fc89b3c72be97baa94b6))
- add `sphericon doctor` to check an Instance's configuration ([cf79b6e](https://github.com/getsphericon/sphericon/commit/cf79b6ebb0a794bb78dbd8de8ae21e58b374955c))
- add a title to every list page, with the add button beside it ([bc4465a](https://github.com/getsphericon/sphericon/commit/bc4465a0eb356186b52e9f54bce41c66e5de7d48))
- add a WAF web ACL on the hosted ALB with a rate rule for mcp and collect ([2e260d6](https://github.com/getsphericon/sphericon/commit/2e260d65ecc6e571a189ad54fceefaf27b67598d)), closes [#266](https://github.com/getsphericon/sphericon/issues/266)
- add CloudWatch alarms and an SNS notification topic for the hosted deployment ([7c3ed36](https://github.com/getsphericon/sphericon/commit/7c3ed36c4e1a5592353a628235f7c3e9ea123f17)), closes [#265](https://github.com/getsphericon/sphericon/issues/265)
- add the audit export stream at GET /api/export/audit ([47112c2](https://github.com/getsphericon/sphericon/commit/47112c2e75b0e0380134ad58433449e477b2deaf)), closes [#432](https://github.com/getsphericon/sphericon/issues/432)
- add the Contacts Export stream ([dcd0f79](https://github.com/getsphericon/sphericon/commit/dcd0f79befc73cc4fea8d79657d3537d783b37e2))
- add the Erasures Export stream ([832ecbd](https://github.com/getsphericon/sphericon/commit/832ecbd168862d3ed00aa56f874bf92c2fd4a3ab)), closes [#431](https://github.com/getsphericon/sphericon/issues/431)
- add the Events Export stream and the shared Export stream foundation ([bd34505](https://github.com/getsphericon/sphericon/commit/bd34505a6a18db618e99bc02614bc7b27e72e93c)), closes [#428](https://github.com/getsphericon/sphericon/issues/428)
- add the Outbound messages Export stream ([03a6bf0](https://github.com/getsphericon/sphericon/commit/03a6bf0ef5c8f9d69b35b73a153bae114187162c)), closes [#429](https://github.com/getsphericon/sphericon/issues/429)
- add through modals, move row actions into a menu and show Integrations on Sending ([1ef7e3e](https://github.com/getsphericon/sphericon/commit/1ef7e3eba4ab87746585a1111524a4a6b12e6ab1))
- an expired license key falls back to the core ([ddef31f](https://github.com/getsphericon/sphericon/commit/ddef31f57a7ff11321ea04b3b50ee2fc68639dbe)), closes [#320](https://github.com/getsphericon/sphericon/issues/320)
- animate page navigation with router view transitions ([8c5dc85](https://github.com/getsphericon/sphericon/commit/8c5dc853bb61493731a1fb66f0a7eee70fe64206))
- anonymous Telemetry report and Release check (ADR 0032) ([#349](https://github.com/getsphericon/sphericon/issues/349)) ([80e0070](https://github.com/getsphericon/sphericon/commit/80e007048203bc2b5d7a51969830275d37825501))
- answer 503 naming the migrate command while migrations are missing ([585785e](https://github.com/getsphericon/sphericon/commit/585785ecefe43443be9d6c4bc8ebf53b0fe44743))
- archive an Integration instead of deleting it (ADR 0049) ([b177fd9](https://github.com/getsphericon/sphericon/commit/b177fd98db018a5324f6107be8e9637bf7df64f4)), closes [#528](https://github.com/getsphericon/sphericon/issues/528)
- **auth:** add the require-email-verification switch for installs without mail ([0e79086](https://github.com/getsphericon/sphericon/commit/0e79086d8909af998ef6334fc18daa1d9a05a5c4))
- **auth:** no endpoint confirms that an address is taken ([#272](https://github.com/getsphericon/sphericon/issues/272)) ([955f923](https://github.com/getsphericon/sphericon/commit/955f9235a86449d02b65830d8932ffb6af5ef45f))
- author email in an embedded editor, the server builds the HTML (ADR 0040) ([#403](https://github.com/getsphericon/sphericon/issues/403)) ([e9f7caf](https://github.com/getsphericon/sphericon/commit/e9f7caff11ef1912dd86a86c20a406f255de6284))
- **auth:** password reset proves the address of an Unverified User (ADR 0030) ([cacc015](https://github.com/getsphericon/sphericon/commit/cacc015dc828336f9b76300307709c14a980e660))
- **auth:** register without a password, verify by link, gate login (ADR 0030) ([238c70c](https://github.com/getsphericon/sphericon/commit/238c70c27d66032e8646b8aff1b11d9b9ae63804))
- **auth:** resend the verification link from the login refusal (ADR 0030) ([0b28e8d](https://github.com/getsphericon/sphericon/commit/0b28e8deb00548199e6ee36d79cfb216c6fa6612))
- **automations:** archive and purge an Automation with the Discard mixin ([b55796d](https://github.com/getsphericon/sphericon/commit/b55796da6e1bd4f92030c81145b349a91b7a40e7)), closes [#493](https://github.com/getsphericon/sphericon/issues/493)
- **billing:** core metering, Live usage and Billing hold for the billing plane (ADR 0027) ([ed42025](https://github.com/getsphericon/sphericon/commit/ed4202557d33ef74279cac1356c7353de9ed2b85))
- **billing:** core metering, Live usage and Billing hold for the billing plane (ADR 0027) ([#257](https://github.com/getsphericon/sphericon/issues/257)) ([ed42025](https://github.com/getsphericon/sphericon/commit/ed4202557d33ef74279cac1356c7353de9ed2b85))
- carry the Registration browser through resend and widen its cookie to the auth prefix ([b1efd01](https://github.com/getsphericon/sphericon/commit/b1efd01de2cf680a984fbb5ed971b94098c99e65))
- close sign-up with SPHERICON_SIGNUP_OPEN and create the first Owner with user create-owner ([7102a29](https://github.com/getsphericon/sphericon/commit/7102a2939da1cd73d2c79da5d37ee6aef8cf5601))
- **collect:** bound batch size and field lengths in the /collect contract ([#261](https://github.com/getsphericon/sphericon/issues/261)) ([bc3e747](https://github.com/getsphericon/sphericon/commit/bc3e7474f2dedb9a2a9eabfc75e93c61a8ec717a)), closes [#94](https://github.com/getsphericon/sphericon/issues/94)
- copy the MCP address from a compact field and drop section borders in settings ([91862c4](https://github.com/getsphericon/sphericon/commit/91862c442fbff2c1fbf7143fad3bd8987a33bc53))
- create, rename and delete Workspaces; address them by id, not slug ([#426](https://github.com/getsphericon/sphericon/issues/426)) ([437c99b](https://github.com/getsphericon/sphericon/commit/437c99bf4aeba1d01bf000138dc1254a6b41dc79))
- cross-fade between pages with React ViewTransition ([019c47b](https://github.com/getsphericon/sphericon/commit/019c47ba5778036f0c94559740e47234d47b5071))
- describe each app section in the docs and link the docs from the header ([d411918](https://github.com/getsphericon/sphericon/commit/d41191821e9104a18d172c384d2190057b2499d6))
- dismiss the Setup checklist ([286e40a](https://github.com/getsphericon/sphericon/commit/286e40af18d74fb7db3ac5a9c11074ea593bf1cc))
- erase an address from the Privacy requests section ([3b6a441](https://github.com/getsphericon/sphericon/commit/3b6a441685f764d6b773ad46bde310ebf7328919)), closes [#422](https://github.com/getsphericon/sphericon/issues/422)
- explain a dead backend in the dev edge instead of an empty 502 ([e1bcc33](https://github.com/getsphericon/sphericon/commit/e1bcc33726087d6507080e98e1069b0f7b85fe54))
- export a found contact from Privacy requests ([0ce4f2a](https://github.com/getsphericon/sphericon/commit/0ce4f2ac76f8354b532c642c0b773842399a0eb1)), closes [#423](https://github.com/getsphericon/sphericon/issues/423)
- inbound provider callbacks are Presets on an Integration ([#362](https://github.com/getsphericon/sphericon/issues/362)) ([1f4e17d](https://github.com/getsphericon/sphericon/commit/1f4e17d44550c231f3ffae3a70e7ea6671630954))
- **infra:** harden the production database: Multi-AZ, deletion protection, backups ([23619ab](https://github.com/getsphericon/sphericon/commit/23619abbfd880ce49eff13434186a82c34c16e18)), closes [#264](https://github.com/getsphericon/sphericon/issues/264)
- **infra:** verify test recipients in SES while the account is in the sandbox ([6595d9e](https://github.com/getsphericon/sphericon/commit/6595d9e4e4d1d505044864d950e3142e82a6567a))
- invite members from a modal, put row actions in a menu and fix nav highlighting ([a3b2746](https://github.com/getsphericon/sphericon/commit/a3b27461994cac669b4abb658e19f377e115de4b))
- **jobs:** prune stale Unverified Users ([#258](https://github.com/getsphericon/sphericon/issues/258)) ([aed31c2](https://github.com/getsphericon/sphericon/commit/aed31c24e0bedc7690132d3f35c1cae00f3fbe69))
- join domains, members join a Workspace by proven email domain ([#514](https://github.com/getsphericon/sphericon/issues/514)) ([d6e005c](https://github.com/getsphericon/sphericon/commit/d6e005c2e1ace17d2a630f714f1c564a41d7b487))
- **licensekey:** issue license keys as Ed25519-signed JWTs ([#343](https://github.com/getsphericon/sphericon/issues/343)) ([d3ced79](https://github.com/getsphericon/sphericon/commit/d3ced793bfff748ef61a1035b8027dd9f59da0bc)), closes [#336](https://github.com/getsphericon/sphericon/issues/336)
- lift a Suppression instead of deleting it (ADR 0049) ([fb20de7](https://github.com/getsphericon/sphericon/commit/fb20de7f1a4ada0a57756873341b9f35b2a385fe)), closes [#526](https://github.com/getsphericon/sphericon/issues/526)
- load event history through /events/batch with backfill and clientEventId ([f11ed75](https://github.com/getsphericon/sphericon/commit/f11ed75e9c51c853d42bb857eef9efc96db83fbd))
- log in with a Passkey that replaces the password and the Second factor ([e6ac217](https://github.com/getsphericon/sphericon/commit/e6ac217dc067ca4571febb45fdebfcefea4a0da6)), closes [#515](https://github.com/getsphericon/sphericon/issues/515) [#516](https://github.com/getsphericon/sphericon/issues/516) [#517](https://github.com/getsphericon/sphericon/issues/517) [#518](https://github.com/getsphericon/sphericon/issues/518) [#519](https://github.com/getsphericon/sphericon/issues/519) [#520](https://github.com/getsphericon/sphericon/issues/520) [#521](https://github.com/getsphericon/sphericon/issues/521) [#522](https://github.com/getsphericon/sphericon/issues/522)
- look up what a Workspace holds for an email in Privacy requests ([2d095e7](https://github.com/getsphericon/sphericon/commit/2d095e77171d899eead4fc9145e12fea140c714b)), closes [#421](https://github.com/getsphericon/sphericon/issues/421)
- one safe command to upgrade an Instance ([#319](https://github.com/getsphericon/sphericon/issues/319)) ([4077686](https://github.com/getsphericon/sphericon/commit/4077686019e7cf3a8c131ebb384ee141949bb215))
- **operator:** abuse detector with warn and freeze tiers (ADR 0026) ([#251](https://github.com/getsphericon/sphericon/issues/251)) ([999b014](https://github.com/getsphericon/sphericon/commit/999b014186338128dfa39097fcf5da752ce3a93f)), closes [#193](https://github.com/getsphericon/sphericon/issues/193)
- **operator:** billing holds distinguished in banner, Audit log and console ([e109b21](https://github.com/getsphericon/sphericon/commit/e109b211fea84ae33b1ab64413afb07ce4476d3e))
- **operator:** hold set and clear report whether they changed anything ([d0dcd83](https://github.com/getsphericon/sphericon/commit/d0dcd8374a2436cdbf8efea6c53153d1bbfa9d49))
- **operator:** read one Workspace's usage on the service surface ([e6e1d39](https://github.com/getsphericon/sphericon/commit/e6e1d395d7910e0b212a095b4c68d6f0a42de7f2))
- read secrets from files with SPHERICON_NAME_FILE ([61ad50e](https://github.com/getsphericon/sphericon/commit/61ad50ef90187fe05814e3b616fcd2cdca33236c)), closes [#324](https://github.com/getsphericon/sphericon/issues/324)
- refuse deleting a Segment that a draft or scheduled Broadcast uses ([ab37d8b](https://github.com/getsphericon/sphericon/commit/ab37d8b8fc3d3436973797dbcbe34f350a9a1d8f)), closes [#491](https://github.com/getsphericon/sphericon/issues/491)
- refuse deleting a Tag, Integration or Sending domain that live work uses ([2892c73](https://github.com/getsphericon/sphericon/commit/2892c733ece019a78558db003e8c31888805c82f)), closes [#494](https://github.com/getsphericon/sphericon/issues/494)
- refuse history on the live path and reserved actions from customers ([0f4c744](https://github.com/getsphericon/sphericon/commit/0f4c74456ee11fd8270b6ce942ab59cb2fb788aa))
- refuse to start while migrations are pending ([3101ebb](https://github.com/getsphericon/sphericon/commit/3101ebb88471f9d5f4b3395f31797d2921634035))
- rotate the encryption key and the JWT secret ([ba3f20b](https://github.com/getsphericon/sphericon/commit/ba3f20b6f4d32ab63e234cbd7136d63215c7a6b6)), closes [#321](https://github.com/getsphericon/sphericon/issues/321)
- search the contacts list by email ([f94b0e6](https://github.com/getsphericon/sphericon/commit/f94b0e6253ffbc7c80de773d099c75b25adacbd1)), closes [#419](https://github.com/getsphericon/sphericon/issues/419)
- **segments:** archive and unarchive a Segment with the Discard mixin instead of deleting it ([7984e48](https://github.com/getsphericon/sphericon/commit/7984e483bbb3f91d746c9e3878ed16fabc2bc0b3)), closes [#527](https://github.com/getsphericon/sphericon/issues/527)
- self-disabling Webhook endpoints and an HTTP step (ADR 0039) ([#382](https://github.com/getsphericon/sphericon/issues/382)) ([3db2add](https://github.com/getsphericon/sphericon/commit/3db2adda297bfae0e347232b175df805466095b9))
- **sending-domains:** archive and unarchive a Sending domain instead of deleting it ([ab69fec](https://github.com/getsphericon/sphericon/commit/ab69fecfe1948b0babb128b801c8528c2c2cab88)), closes [#529](https://github.com/getsphericon/sphericon/issues/529)
- ship a docker compose file with a one-shot migrate service ([84018f2](https://github.com/getsphericon/sphericon/commit/84018f27390f955274d41e1f38efbea821947955))
- short-lived MCP access tokens with rotating refresh tokens ([4531279](https://github.com/getsphericon/sphericon/commit/4531279f166b5db8c3e92b3125307f9944c9d38f)), closes [#361](https://github.com/getsphericon/sphericon/issues/361)
- show a Setup checklist on the Overview until the first email is sent ([19e6a96](https://github.com/getsphericon/sphericon/commit/19e6a96e2137828e78a347c545350f51472c1daa))
- show a styled page for an address no route matches ([0377629](https://github.com/getsphericon/sphericon/commit/03776290079d59eca5f34a4ca895590b34498078))
- show the DKIM record and a check-now action on a pending Setup checklist step ([88344e6](https://github.com/getsphericon/sphericon/commit/88344e6ddb3ab6460c0d6ca8e6263fd53ff7ce9b)), closes [#401](https://github.com/getsphericon/sphericon/issues/401)
- show the fault of a 500 on the page in development ([fc5b2c6](https://github.com/getsphericon/sphericon/commit/fc5b2c65d5f8e520741bbea5584dcf9f0c77361c))
- sign in with Google and GitHub ([#483](https://github.com/getsphericon/sphericon/issues/483)) ([0331e79](https://github.com/getsphericon/sphericon/commit/0331e79f6cd54b6ed75f85cb2aa74a37dbb1da28)), closes [#434](https://github.com/getsphericon/sphericon/issues/434) [#435](https://github.com/getsphericon/sphericon/issues/435) [#436](https://github.com/getsphericon/sphericon/issues/436) [#437](https://github.com/getsphericon/sphericon/issues/437) [#438](https://github.com/getsphericon/sphericon/issues/438) [#439](https://github.com/getsphericon/sphericon/issues/439) [#440](https://github.com/getsphericon/sphericon/issues/440) [#441](https://github.com/getsphericon/sphericon/issues/441) [#442](https://github.com/getsphericon/sphericon/issues/442)
- sign releases with cosign and attach an SBOM ([a132d7f](https://github.com/getsphericon/sphericon/commit/a132d7fd59a690d63d0bc45b54b3b22951c18458)), closes [#322](https://github.com/getsphericon/sphericon/issues/322)
- sign the User in when the verification link is followed ([#406](https://github.com/getsphericon/sphericon/issues/406)) ([8cc0221](https://github.com/getsphericon/sphericon/commit/8cc02215b33746ebcf6144155f5803521488f4d0))
- **site:** billing link on the hold banner, set by BILLING_URL ([a71e08c](https://github.com/getsphericon/sphericon/commit/a71e08c2e65171e58aa6a698cdffefdada6de4cf))
- split workspace settings into General, Team, Tracking, Sending, Developers and MCP pages ([dd93e75](https://github.com/getsphericon/sphericon/commit/dd93e75452c22368e17bed5f20fd6751f1144791))
- stack notifications and show pending invitations as a tab ([9b25bc9](https://github.com/getsphericon/sphericon/commit/9b25bc98fe3cb9dcc2455d02aecb765e953870d3))
- support Client ID Metadata Documents for MCP clients ([39d65e6](https://github.com/getsphericon/sphericon/commit/39d65e6e6c5d0a242f52c7e6a178f77c57e06074)), closes [#360](https://github.com/getsphericon/sphericon/issues/360)
- take the password at registration and bind the verify link to its browser ([#407](https://github.com/getsphericon/sphericon/issues/407)) ([9c8fc32](https://github.com/getsphericon/sphericon/commit/9c8fc32f629a80656ac0f6587665374aa4d8a09c))
- Tracking domain for the links in a Sending domain's mail (ADR 0038) ([#385](https://github.com/getsphericon/sphericon/issues/385)) ([c9f5177](https://github.com/getsphericon/sphericon/commit/c9f51778b9a5776cdde6f6485ab2d9198ef73dfc))
- **ui:** add a Tags page that deletes a Tag and names what uses it ([bbe8bd1](https://github.com/getsphericon/sphericon/commit/bbe8bd1524ba9f6fa5c05f8ee848fbef7701f558))
- usage metering and operator holds on the Operator surface ([#236](https://github.com/getsphericon/sphericon/issues/236)) ([f512684](https://github.com/getsphericon/sphericon/commit/f512684d0957506046581432a6cc1cc3588697b9)), closes [#224](https://github.com/getsphericon/sphericon/issues/224)

### Bug Fixes

- a Broadcast's claim and its send job are one transaction ([10d28db](https://github.com/getsphericon/sphericon/commit/10d28db0e317e7d11c93f10d900e74bd01f466fe))
- a license key that is not valid yet is refused ([1c97e02](https://github.com/getsphericon/sphericon/commit/1c97e0250a310b302b41ae0936ea19334c34962b))
- a queued plan job cannot claim a Broadcast that was unscheduled after its due check ([98c7f72](https://github.com/getsphericon/sphericon/commit/98c7f7203f9e9c2bb2cd3591b3dff1df2fa22ffa))
- a stale DKIM check no longer reports a second flip of a Sending domain ([4b61e11](https://github.com/getsphericon/sphericon/commit/4b61e11e3e835f9bb251a27b1f59eb5045e46465))
- **accounts:** audit the Verified email an accepted Invitation proves ([bd00e28](https://github.com/getsphericon/sphericon/commit/bd00e282a541cff034609ecd6091d4361b00c936))
- **accounts:** invitation to an unverified address needs name and password (ADR 0030) ([c2c66f3](https://github.com/getsphericon/sphericon/commit/c2c66f3a0a7a5fbb7e93d22d67b096a0f03e026b))
- answer a validator failure with 422, refuse NUL characters and log every 500 ([a778d8f](https://github.com/getsphericon/sphericon/commit/a778d8faed00e544fe4fe220b9c3dd6036c93216))
- apply dev migrations with goose so the start guard sees them ([0c770b9](https://github.com/getsphericon/sphericon/commit/0c770b92dcec2a93734bd9f54034b79fb8e068f7))
- archived Segments, Integrations and Sending domains in rates, new work and tag lookups ([cfc55d6](https://github.com/getsphericon/sphericon/commit/cfc55d62955b8dcefbcec280ff691611e466e95e)), closes [#525](https://github.com/getsphericon/sphericon/issues/525)
- **automations:** lock steps saves against Enroll and keep archived Automations out of status and counts ([980ea5b](https://github.com/getsphericon/sphericon/commit/980ea5b1a284e2fb2fa18c99772315c2027a040b))
- broadcast status is a stateless table so a late plan job cannot regress sent or failed ([13b9216](https://github.com/getsphericon/sphericon/commit/13b921639a4adfddefbe5495867812fb308aa5fb))
- build the nightly race run with cgo ([0ff33a1](https://github.com/getsphericon/sphericon/commit/0ff33a124de0950e665220378e5fa610fd3abb3c))
- check out the tags in the nightly contract job ([f5d6cdf](https://github.com/getsphericon/sphericon/commit/f5d6cdf5036a1e2c8c49a9afd03a4893b50adfd4))
- check the schema per request in development only ([c5f0956](https://github.com/getsphericon/sphericon/commit/c5f0956ab3d4a84f74b18ccb05cc85c21ff87792))
- correct two comments and sign sessions through the verifier's primary service ([fdc310a](https://github.com/getsphericon/sphericon/commit/fdc310a1a3a88e1839c3d37636e454a62581afc4))
- create the database again between the drop and the migrate in db:reset ([613fb7a](https://github.com/getsphericon/sphericon/commit/613fb7afb5754e18f180678225f0717dea9fa755))
- drop the stale pgx pool alert and revert comment, re-wrap a config comment ([1f7e7c7](https://github.com/getsphericon/sphericon/commit/1f7e7c7090ecde2ad313f84997a7dd4a4102abc3))
- drop the used token from the verify-email address so a reload does not offer the form again ([02a8b16](https://github.com/getsphericon/sphericon/commit/02a8b163df2dd4602362a894b7ff61a807fa9e48))
- email verification gates access, closing account pre-hijacking ([#248](https://github.com/getsphericon/sphericon/issues/248)) ([ab47c31](https://github.com/getsphericon/sphericon/commit/ab47c3171ceea5a4813333d9d41077a4e4c9387a))
- **emailrender:** refuse Liquid include and render tags ([#238](https://github.com/getsphericon/sphericon/issues/238)) ([44fa0ae](https://github.com/getsphericon/sphericon/commit/44fa0aedd2baec8c066cf228b3eb7985f18f7b73))
- fence an Automation step's mail and HTTP call against an exit of the Enrollment ([ccd2b08](https://github.com/getsphericon/sphericon/commit/ccd2b088a80bdac9e8b4368f4123442d14ad93dc))
- fill missing 5xx series in the ALB alarm and fix alarm doc references ([eb513f3](https://github.com/getsphericon/sphericon/commit/eb513f3f4b2e4ebbdb2eb129bcad555bde8f1c2e)), closes [#265](https://github.com/getsphericon/sphericon/issues/265)
- give check:infra a Terraform data dir of its own so it needs no AWS credentials ([484d6f4](https://github.com/getsphericon/sphericon/commit/484d6f4cc72b827cae80ace901508200f668584d))
- give empty tables a minimum height so the EmptyState shows ([f50151c](https://github.com/getsphericon/sphericon/commit/f50151caba16a56efe4a3e1b49929b504b268cde))
- harden User deletion after review (adr 0050) ([fb8cefa](https://github.com/getsphericon/sphericon/commit/fb8cefa8ecf80170967ea4ab57f4c5ba62d7e906)), closes [#509](https://github.com/getsphericon/sphericon/issues/509)
- highlight only the current section in the sidebar ([292de40](https://github.com/getsphericon/sphericon/commit/292de40691383e6d119715e34fd487ac13485d63))
- i18n key order, route-glue coverage and a moved path after [#286](https://github.com/getsphericon/sphericon/issues/286) ([#288](https://github.com/getsphericon/sphericon/issues/288)) ([2b32fbb](https://github.com/getsphericon/sphericon/commit/2b32fbbb6ae5112c6852ddc965e6a71470011152))
- **integrations:** stop members redirecting stored SMTP/SES credentials ([#250](https://github.com/getsphericon/sphericon/issues/250)) ([567df4a](https://github.com/getsphericon/sphericon/commit/567df4af4f0e9d1eddcf74532a70d444c47ae5a4))
- keep the Suppression contact index whole so it also serves the workspace foreign key ([b4de2cc](https://github.com/getsphericon/sphericon/commit/b4de2cc90c5f1da53ec3809796af33c92c1447a9))
- keep the upstream status out of metadata fetch errors and document the allowlist effect ([47f907d](https://github.com/getsphericon/sphericon/commit/47f907dd74eb16ae8160f05d68deacb419e28570)), closes [#360](https://github.com/getsphericon/sphericon/issues/360)
- let noNUL pass a request that has no body ([5abe903](https://github.com/getsphericon/sphericon/commit/5abe903f6dc294d9bc0795dc1ce7cb926e86b154))
- list revoked tokens as revoked, honour scope narrowing on refresh, index refresh tokens ([55f12da](https://github.com/getsphericon/sphericon/commit/55f12da7431dda386b934cafa354fda848130bd7))
- log what the WAF counts or blocks so count mode can be reviewed ([29e1206](https://github.com/getsphericon/sphericon/commit/29e12060ff5e5f21ac2f8972d1f3e42bc5a96b16))
- make email verification atomic and the invitation session check authoritative ([18c6663](https://github.com/getsphericon/sphericon/commit/18c6663a7dc1ed572bfa8baaba7c1ad306147162))
- **migrations:** finish the Enrollment version constraints in the definition drop ([aa89d69](https://github.com/getsphericon/sphericon/commit/aa89d6988f6ab396b666fa07a1142812f536bed6)), closes [#489](https://github.com/getsphericon/sphericon/issues/489)
- **migrations:** finish the version constraints in the backfill job and guard the rename ([38b0311](https://github.com/getsphericon/sphericon/commit/38b0311aac3bcceb6f59dbc086dd9202e893133c))
- **migrations:** sort the Automation version migrations after main and index them by the workspace rule ([9cdcfb5](https://github.com/getsphericon/sphericon/commit/9cdcfb51764e46fd2c9fd9f93fafcac84f2f9bb2))
- move the docs link next to the logo in the header ([83c220e](https://github.com/getsphericon/sphericon/commit/83c220e02d5b8f56f59ecc6a140220324161266e))
- name the verification token claims, fold the register paths and keep a retry on verify ([d3ccc15](https://github.com/getsphericon/sphericon/commit/d3ccc15d4eb2f40f33b0324410b1879a61590728))
- one email rule for Privacy requests, validation message and page tests ([36cc749](https://github.com/getsphericon/sphericon/commit/36cc749a0d838f362ef813b472fe643c6166044e)), closes [#420](https://github.com/getsphericon/sphericon/issues/420)
- point check:infra at its own Terraform data dir by an absolute path ([7e92a17](https://github.com/getsphericon/sphericon/commit/7e92a1771bc40b2fe3ee089c4d218c7f06b340b8))
- publish a repeated clientEventId once per batch and tidy the rejection seam ([4019ef5](https://github.com/getsphericon/sphericon/commit/4019ef5ba2bd59707ab24e7c3bbcdd8e0020e7c3))
- refuse a System-sender Test send with no From, cover its caps and checklist step ([5056eed](https://github.com/getsphericon/sphericon/commit/5056eed09b1fd6d4ce76bd1ae3d3ab149ed6b219))
- remove dismissing the Setup checklist ([c3f6424](https://github.com/getsphericon/sphericon/commit/c3f64249be38fe48cf31abb78f7a6423dbaa96db))
- repair the nightly race, contract and vulnerability jobs ([7c38f98](https://github.com/getsphericon/sphericon/commit/7c38f98a503819b1c9f7dda0a3af2eb5d6665415))
- review findings on billing (in-flight sends, billing audit detection, banner) ([#259](https://github.com/getsphericon/sphericon/issues/259)) ([561e439](https://github.com/getsphericon/sphericon/commit/561e4395ccbaf96779a5c030547976984af80d26))
- review findings on the Export streams ([82f5085](https://github.com/getsphericon/sphericon/commit/82f5085a473cd1b26c02221de4551a3e6dc4a342))
- router tests no longer wait on transactions of other databases of the shared server ([7d9588d](https://github.com/getsphericon/sphericon/commit/7d9588d59e74675c07018b9a8a88fab567832a2d))
- saturate the deferral delay instead of overflowing it ([52b46d4](https://github.com/getsphericon/sphericon/commit/52b46d493159b8cad64d9e727757ce898a0f64fc))
- **segments:** bind custom field keys and compile rules to generated ent predicates ([#237](https://github.com/getsphericon/sphericon/issues/237)) ([639dd3b](https://github.com/getsphericon/sphericon/commit/639dd3b63a460ea9dcb7b6c61f6b8e994d31fc55))
- **segments:** the compiler tells rules from groups by kind, not by their fields ([74209ad](https://github.com/getsphericon/sphericon/commit/74209adacc929e91b37847cc844377ebf77ab18b))
- **server:** rely on the global body cap in the hooks handler and pin the /mcp 413 ([#260](https://github.com/getsphericon/sphericon/issues/260)) ([19e8e22](https://github.com/getsphericon/sphericon/commit/19e8e22c2dfb863b8d29b147dfba802e4aa4d1a3))
- sign in from an invitation is a router link, not an onClick navigate ([8531260](https://github.com/getsphericon/sphericon/commit/853126005b48d570d12548120dbea56f1582dafd))
- sign the image with docker_signs all and tighten the verify docs ([bf6afa4](https://github.com/getsphericon/sphericon/commit/bf6afa476e364190733eb56988ec87764d3e3193))
- **site:** declare the 409 of a Workspace restore past its window in the contract ([62f2044](https://github.com/getsphericon/sphericon/commit/62f2044bfae7af029588c338bb8aed7c710ddfa8))
- **staff:** give the erasure requester and the license feature their own names ([#300](https://github.com/getsphericon/sphericon/issues/300)) ([32073bf](https://github.com/getsphericon/sphericon/commit/32073bf7d6c312c0f01500fdbd80c2d60f3786b6))
- state in the contract that an id is up to 18 digits and that every operation can answer 400 and 429 ([aaa6518](https://github.com/getsphericon/sphericon/commit/aaa6518fa618169b9e5857ff92c0385f6829c2a7))
- stop settings titles repeating the page title and keep the quickstart about the product ([b0add13](https://github.com/getsphericon/sphericon/commit/b0add139fa539f91bed1b05feae7881a3ffd5b30))
- tell the Owner why a Tracking domain is stuck, trust loopback only, localize the DKIM notice ([fecede0](https://github.com/getsphericon/sphericon/commit/fecede09824343c00e7879a550bf0ea46d88dd2c))
- usage close isolation, invitation audit and strict segment kind ([6943e64](https://github.com/getsphericon/sphericon/commit/6943e6470c25d58f6813b8640bc4f29ed5b75f68))
- **usage:** bound the service listener, cheapen the contacts peak and share the hold expiry rule ([#249](https://github.com/getsphericon/sphericon/issues/249)) ([43e9389](https://github.com/getsphericon/sphericon/commit/43e93891313bcd35275f376b1534b8b151f9d2cb))
- **usage:** one failing Workspace no longer stops the others from closing ([2724896](https://github.com/getsphericon/sphericon/commit/2724896c2929b444c62be0c8df018405043875d4))
- validate the create-owner email, take email first at every layer, match false case-insensitively ([9329764](https://github.com/getsphericon/sphericon/commit/9329764bd5c2f26fff18131f29e653e64bd91fc8))
- write Sphericon with a capital letter in every user-facing text ([6f81737](https://github.com/getsphericon/sphericon/commit/6f817379e6fd942fd2d64d2a26ec54ffb795c1df))

### Performance Improvements

- **test:** hash token secrets at bcrypt's minimum cost in tests ([#276](https://github.com/getsphericon/sphericon/issues/276)) ([74f1397](https://github.com/getsphericon/sphericon/commit/74f139792458683b3639d4207cd3ca870f8d6235))
- **test:** run test packages in parallel, each on its own database; shuffle only in CI ([#283](https://github.com/getsphericon/sphericon/issues/283)) ([1766f9a](https://github.com/getsphericon/sphericon/commit/1766f9aa3f565a5ec880b334d94aa05d896fea76))

### Code Refactoring

- a broadcast recipient holds no delivery state and figures are not stored ([b5fe04d](https://github.com/getsphericon/sphericon/commit/b5fe04dd1fb2ed24c95e3f4a371ba502dcb1f33b)), closes [#485](https://github.com/getsphericon/sphericon/issues/485)
- archive a sent Broadcast with the Discard mixin instead of deleting it ([ed8ef77](https://github.com/getsphericon/sphericon/commit/ed8ef779737bf5d7a23e80263f4c649317e9194a))
- **automations:** version an Automation's steps ([f052b80](https://github.com/getsphericon/sphericon/commit/f052b8061fd38362f1522b28ecc462b0475dca25))
- index every workspace and foreign key column, drop redundant prefix indexes ([f742920](https://github.com/getsphericon/sphericon/commit/f742920cf8a5263bc0c9c2b469c06b763932f6c3))
- rename the river pool size, drop the queue alias ([3c74824](https://github.com/getsphericon/sphericon/commit/3c74824e3ed7dd346e078d3f2fc8b10bf7c91778))
- ship the English locale only ([c3011b8](https://github.com/getsphericon/sphericon/commit/c3011b85f2d4f2933956e874224cbccb1a4fd531))
- the database enforces every enum, the public id length and the telemetry setting ([4411e87](https://github.com/getsphericon/sphericon/commit/4411e872438e138f208b57bbd9548e2f33606430))
- **workspaces:** name the deletion time discardedAt in the site, staff and service contracts ([a56c7ed](https://github.com/getsphericon/sphericon/commit/a56c7ed7bc4a32404fca39cc8e9492193191c9ad))

## [0.1.2](https://github.com/getsphericon/sphericon/compare/v0.1.1...v0.1.2) (2026-10-11)

### Features

- **docs:** serve the documentation at docs.getsphericon.app ([#220](https://github.com/getsphericon/sphericon/issues/220)) ([884e516](https://github.com/getsphericon/sphericon/commit/884e51696dfaff0e93161ffc2e426046a91373f3))
- **infra:** serve the MCP surface on mcp.getsphericon.app ([f29a81b](https://github.com/getsphericon/sphericon/commit/f29a81b34434e8212e9d7d73c8de37a4f2982fa6))
- **mcp:** serve the MCP resource from an optional dedicated host (MCP_URL) ([72ef0af](https://github.com/getsphericon/sphericon/commit/72ef0afedad7caf09807daf906e5cea028be15a1))
- **operator:** Operator identity, /operator surface and console v1 (ADR 0026) ([#215](https://github.com/getsphericon/sphericon/issues/215)) ([2210e75](https://github.com/getsphericon/sphericon/commit/2210e756d3d67ee58fbd9f4f83f77e2ae9b080dd))

### Bug Fixes

- **infra:** keep RDS backup retention within the AWS free plan limit ([20ba3b1](https://github.com/getsphericon/sphericon/commit/20ba3b1b62b331f25d92215845994a6a84a734a2))

## [0.1.1](https://github.com/getsphericon/sphericon/compare/v0.1.0...v0.1.1) (2026-10-10)

### Features

- **infra:** host on AWS (ECS Fargate, RDS, Route 53, SES), supersede ADR 0028 ([48ad17b](https://github.com/getsphericon/sphericon/commit/48ad17b60977e0fed57459c312bef25c16bd0fe9))
- **infra:** move the product to getsphericon.app, managed entirely by Terraform ([0c24e2c](https://github.com/getsphericon/sphericon/commit/0c24e2c3ace70242beda98b662d13f8d4d6d7ec4))

### Bug Fixes

- **release:** publish the image under the getsphericon organization ([b306731](https://github.com/getsphericon/sphericon/commit/b306731c35581b8427ea601fe4067a7a205234a7))

## 0.1.0 (2026-10-10)

### ⚠ BREAKING CHANGES

- **segments:** remove Segment type; a Segment is always a rule

### Features

- **api:** add-suppression and unsubscribe operations in /api and MCP ([#55](https://github.com/mokevnin/sphericon/issues/55)) ([5bce053](https://github.com/mokevnin/sphericon/commit/5bce05398c3bb84782f49a9cbf5e774785f763f2))
- **api:** broadcast drafts, audience, test-send and report in /api and MCP ([dfd78b2](https://github.com/mokevnin/sphericon/commit/dfd78b23a4595c27bec5837a9a16bcb18c573b09))
- **api:** manage Integrations through the external API ([402306f](https://github.com/mokevnin/sphericon/commit/402306fe14c0d445cda6aa61dc4e131807c0a1f7))
- **api:** manage Sending domains through the external API ([5d0e0b4](https://github.com/mokevnin/sphericon/commit/5d0e0b403a137feca936bf0d3b64d6ec5e1c3243))
- **api:** rails-style resourceful URLs via TypeSpec CRUD templates ([0628507](https://github.com/mokevnin/sphericon/commit/062850790be59c10cdba27c0b20ef724e10fc2d1))
- **api:** read-only custom fields, sending domains and complaint/bounce rates ([#54](https://github.com/mokevnin/sphericon/issues/54)) ([3ebda14](https://github.com/mokevnin/sphericon/commit/3ebda149ff16dc41743337d47c6777878c03a7db))
- **api:** segments CRUD and preview in the external API ([be9cbda](https://github.com/mokevnin/sphericon/commit/be9cbdaa22e933b58755d8f5ef2330041857070f))
- **api:** templates and webhooks in /api ([a50b2a2](https://github.com/mokevnin/sphericon/commit/a50b2a2ab2b4d9219b5624584345f933e9855f5b))
- **apitokens:** one module mints and revokes API tokens; a token cannot grant what it lacks ([2cae730](https://github.com/mokevnin/sphericon/commit/2cae73041f554736c5a624b90308291829a0a8b9))
- **auth:** a single login route; remove the library /auth/ and avatar routes ([30feed3](https://github.com/mokevnin/sphericon/commit/30feed3a6ee20244577f0edcfdfb4810a7e34494))
- **auth:** add login link to register page ([b3f70de](https://github.com/mokevnin/sphericon/commit/b3f70deab821143ca99c6bd526e4551973dc7f6e))
- **auth:** email Users when a Second factor is required and before their grace ends ([6bd3a2a](https://github.com/mokevnin/sphericon/commit/6bd3a2a1cfd658771cab3fcd59df39d2bbcb48c8)), closes [#191](https://github.com/mokevnin/sphericon/issues/191)
- **auth:** enforce session expiry and carry user id and epoch in the session token ([ceb8d75](https://github.com/mokevnin/sphericon/commit/ceb8d754aacaeabef904ed6b1a6524d9abde4808))
- **auth:** enforced session expiry, session epoch, TOTP second factor and two-step login (ADR 0020) ([a54fb7c](https://github.com/mokevnin/sphericon/commit/a54fb7c3cd66360eb67ff94cd06d29b4fc2e4a23))
- **auth:** enforced session expiry, session epoch, TOTP second factor and two-step login (ADR 0020) ([#195](https://github.com/mokevnin/sphericon/issues/195)) ([a54fb7c](https://github.com/mokevnin/sphericon/commit/a54fb7c3cd66360eb67ff94cd06d29b4fc2e4a23))
- **auth:** enroll a TOTP Second factor with Recovery codes ([ad0c3b8](https://github.com/mokevnin/sphericon/commit/ad0c3b843d1869ccbfd84f78a768dca912900a31))
- **auth:** let a withheld Owner or Admin lift the requirement from the SPA ([cb88630](https://github.com/mokevnin/sphericon/commit/cb8863089a617c74b9b71410586c01f003565d1f))
- **auth:** mark the JWT cookie Secure when served over HTTPS ([5d7297d](https://github.com/mokevnin/sphericon/commit/5d7297d9e754bc94041acecebbd76253220e2166))
- **auth:** password reset, email verification, and email change ([b732f56](https://github.com/mokevnin/sphericon/commit/b732f56a58b37994846a8b1218aeab2405384644))
- **auth:** rate limit forgot-password without revealing accounts ([9cbda8e](https://github.com/mokevnin/sphericon/commit/9cbda8efb438d8dda7d9e306a10fc4159359e390))
- **auth:** require a Second factor for a Workspace with a grace period ([32d4e78](https://github.com/mokevnin/sphericon/commit/32d4e788147c282cc4440d2d4c6059925cb5fde6)), closes [#190](https://github.com/mokevnin/sphericon/issues/190)
- **auth:** reset another User's Second factor (Owner/Admin and operator command) ([7a71da0](https://github.com/mokevnin/sphericon/commit/7a71da06ebbb36315f35b47fea5427a8c0d48799)), closes [#192](https://github.com/mokevnin/sphericon/issues/192)
- **auth:** revoke sessions on password change, reset, email change and sign-out-everywhere ([7ebf7ad](https://github.com/mokevnin/sphericon/commit/7ebf7ad4efe1cacc08682418e258d577bd92886a))
- **auth:** self-service account pages + profile email management ([4713e61](https://github.com/mokevnin/sphericon/commit/4713e61dd6208c55518279313fe676a610f0a7da))
- **auth:** throttle login per account with exponential delay ([6291441](https://github.com/mokevnin/sphericon/commit/629144150ce7f5189df03d6da4cf7ecd24630f50))
- **auth:** two-step login with TOTP or Recovery code ([49976b2](https://github.com/mokevnin/sphericon/commit/49976b2c561929210a03095b3840296f565d06c3))
- **automations:** sync workflow builder theme with Mantine color scheme ([1deee46](https://github.com/mokevnin/sphericon/commit/1deee4650008b1659cc7c9602397630d6d612d63))
- **config:** fail fast on weak production JWT secrets and make examples safe ([7fcf520](https://github.com/mokevnin/sphericon/commit/7fcf52026de314056cff5102dbb20b48b7a80a7e))
- **contacts:** emit PII-free contact.erased Event and webhook on Erasure ([eb06f3f](https://github.com/mokevnin/sphericon/commit/eb06f3ffbe84e84f72c7867f862f8a370c245ad9))
- **contacts:** erase a Contact by id (delete is Erasure, ADR 0021) ([8783bbb](https://github.com/mokevnin/sphericon/commit/8783bbb668cb506cb0b05c901433478a548e080f))
- **contacts:** erase by email and by visitor_id ([1d97f28](https://github.com/mokevnin/sphericon/commit/1d97f282f057a0d6bb32bd61812f6a594dd94305))
- **contacts:** stop in-flight work and clear internal queues on erasure ([119f7a4](https://github.com/mokevnin/sphericon/commit/119f7a4fdf45be03369ac7d05e3a76933a24303c))
- **contacts:** subject-access export of one Contact ([32c3d2f](https://github.com/mokevnin/sphericon/commit/32c3d2f770d5a837f48f21a3b190161277204de3))
- **db:** bound Postgres pools, export pool stats, explicit river retention ([816d5c8](https://github.com/mokevnin/sphericon/commit/816d5c8cae8ae7f4f241ca5351c9b77d08b83986))
- **deploy:** add Helm chart with migrate hook and check:helm ([2a3b753](https://github.com/mokevnin/sphericon/commit/2a3b753588fce2c2e924964a2ee9b48eec6c86a7))
- **dev:** one Postgres for all checkouts, started by an idempotent db:up ([d2f295f](https://github.com/mokevnin/sphericon/commit/d2f295f4aa9d7fa81e59236a4f5049a68cf1b623))
- **dev:** per-worktree dev stack ports and origin ([2961828](https://github.com/mokevnin/sphericon/commit/296182885ea4ce53b877c6fe5181456f870ca647))
- **dev:** shared Postgres profile and per-checkout scratch database names ([6d55b8c](https://github.com/mokevnin/sphericon/commit/6d55b8cec30c1b3d18845083f5d64f392dffe209))
- **dev:** worktrees:gc sweeps databases and daemon state of deleted worktrees ([7ee8a95](https://github.com/mokevnin/sphericon/commit/7ee8a9532d549b7294298524a040c5f05f02a093))
- edit Integration send limits and show effective limit and usage ([dc079a3](https://github.com/mokevnin/sphericon/commit/dc079a360327b2d88485c9698f01e4f13ba21c9e))
- **ee:** advanced retention prunes the audit log ([47fe2c0](https://github.com/mokevnin/sphericon/commit/47fe2c0deff07bc552c8b008716b5b1d98e2bd04))
- **ee:** align audit diff keys with the explicit entries (from/to, changed marker) ([d6c351e](https://github.com/mokevnin/sphericon/commit/d6c351ed142c9fe2cc39732c716e7e802dfc0b6e))
- **ee:** audit access and configuration entities ([e0cb2d9](https://github.com/mokevnin/sphericon/commit/e0cb2d9f37157b6daeb418fbaf6a8a1011d16981))
- **ee:** audit capture in the scoped client, Tag first ([a3e448f](https://github.com/mokevnin/sphericon/commit/a3e448f589a88356eb6ab9eebbaafe9beec7b093))
- **ee:** audit content, audience and Contact changes ([47341f3](https://github.com/mokevnin/sphericon/commit/47341f31be0a3af552ca243d0d6d80f65bfc6111))
- **ee:** audit explicit actions (invitation, login, password change, suspension) ([cc474c0](https://github.com/mokevnin/sphericon/commit/cc474c088c6b8fde262365239b1b116c61c9a91e))
- **ee:** audit log (spec [#110](https://github.com/mokevnin/sphericon/issues/110)) ([65b0ae7](https://github.com/mokevnin/sphericon/commit/65b0ae742f8ec01539a3ad3fe0f75e03dcae9cf4))
- **ee:** audit log CSV export and /api read with audit:read scope ([0f80ff6](https://github.com/mokevnin/sphericon/commit/0f80ff6a8393cc1f812fda2140bc1845223086fd))
- **ee:** audit log filters, diff view and change-history links ([dacef11](https://github.com/mokevnin/sphericon/commit/dacef118ee4c1df57f9c3e6c693230533fa39f6a))
- **ee:** audit log retention setting, /api filters, audited export, safer snapshots ([926c63d](https://github.com/mokevnin/sphericon/commit/926c63df2661d41dd63a7428903bbe19a862531d))
- **ee:** audit log skeleton, a role change is recorded and listed ([23db54c](https://github.com/mokevnin/sphericon/commit/23db54c4b83cc7b6e17d3965fd520d633415968b))
- **ee:** audit retention control and audit UI tests ([ab582a1](https://github.com/mokevnin/sphericon/commit/ab582a14a202412ee4e7fafb86b46ef47c0a2356))
- **ee:** forward audit entries to Webhook endpoints ([76cef23](https://github.com/mokevnin/sphericon/commit/76cef23896c45199aac5246567915fae5699a635))
- **events:** delete analytical Events past EVENTS_RETENTION_DAYS ([427de7c](https://github.com/mokevnin/sphericon/commit/427de7c82333cf41eecdd2fb1b82560d6e0287b0))
- **events:** prune the domain-event outbox below the slowest consumer ([68e4d50](https://github.com/mokevnin/sphericon/commit/68e4d50001ecb898116be0168abef74b6174f78e))
- **export:** typed contact export document; river API for test queue access ([66a8fec](https://github.com/mokevnin/sphericon/commit/66a8fec0826cc1105ec6698a0603c17ba3738c80))
- expose Integration effective send limit, source and 24h usage ([8183b7e](https://github.com/mokevnin/sphericon/commit/8183b7e7142820f558940401bf25fcd68d9c3913))
- **external:** automations in /api with tag steps, activate behind a second lock ([6e06db3](https://github.com/mokevnin/sphericon/commit/6e06db32dbe02f4eceb0a9616fa31ddf72c47d0b))
- **external:** batch upsert of contacts and batch record of events ([bd717be](https://github.com/mokevnin/sphericon/commit/bd717be8e45f508f279923f3184980735339b22c))
- **frontend:** migrate Templates to the resource form module ([55906e1](https://github.com/mokevnin/sphericon/commit/55906e1b1aaf1c372f56502bc9046bc95cf6a654))
- **frontend:** resource form lifecycle module, proven on Contacts ([1335b6c](https://github.com/mokevnin/sphericon/commit/1335b6c663c6085e409ec7e7a1f1a9041d3c3380))
- **i18n:** instance-level ru/en/es localization ([4ca2d88](https://github.com/mokevnin/sphericon/commit/4ca2d889777df1d7f2b9c0d63a281d697777a132))
- **infra:** SaaS infra in Terraform ([#214](https://github.com/mokevnin/sphericon/issues/214)) ([27691b2](https://github.com/mokevnin/sphericon/commit/27691b21d2d3c8ee040fa7bdad7ac3b6b31e7d2b))
- **mcp:** add oauth 2.1 for claude.ai connectors ([b9fe50a](https://github.com/mokevnin/sphericon/commit/b9fe50af82496b4781fd2f5de48a347290ad4c4e))
- **mcp:** mark contact-supplied fields as untrusted in tool results ([87bf6e1](https://github.com/mokevnin/sphericon/commit/87bf6e179652f88fe042e815999cc12ea66612e7))
- **mcp:** serve shipped playbooks as MCP prompts and grant authoring scopes to OAuth connectors ([5c9f116](https://github.com/mokevnin/sphericon/commit/5c9f116341efdf3a7d11ee289213f3428879a35b))
- **mcp:** serve the external API as MCP tools at /mcp ([7b14dbb](https://github.com/mokevnin/sphericon/commit/7b14dbb34bab37b9b79a36cdb60f7107b6ccaffc))
- merge ticket-92 metrics listener into spec-91 integration ([045c11f](https://github.com/mokevnin/sphericon/commit/045c11f4f483ca609d4180fb4032001385ee4fde))
- **metrics:** count provider deferrals apart from send errors ([bc085f9](https://github.com/mokevnin/sphericon/commit/bc085f921140189874daa6dc3faec91a37f0e232))
- **metrics:** export outbox lag, queue depth and send outcomes ([b487d7e](https://github.com/mokevnin/sphericon/commit/b487d7eb5416acbb77b51a76b737512be721e75e))
- operations docs, retention, pools, metrics, Helm, security policy ([a6474f0](https://github.com/mokevnin/sphericon/commit/a6474f08a7f2381dadb12ded3b3abc12fcfa840d))
- **outbound:** classify provider too-fast and quota replies as Deferral ([57387c0](https://github.com/mokevnin/sphericon/commit/57387c0c00e36274000fe437db8dff8677ebabe8))
- **outbound:** count transactional sends against the send rate limit ([6b3815a](https://github.com/mokevnin/sphericon/commit/6b3815aebaba5946e2d4e0afcd7655d82d28757b))
- **outbound:** route every send surface through one Outbound send module ([34e150b](https://github.com/mokevnin/sphericon/commit/34e150be510b50aed7c95d28589388c4a4d41ef2))
- pace Broadcast recipients at the Send rate limit and expose progress and ETA ([42f3eec](https://github.com/mokevnin/sphericon/commit/42f3eec86155769b3ed1cd60c4483d445f3eb223)), closes [#123](https://github.com/mokevnin/sphericon/issues/123)
- rate limiting for public and authenticated endpoints (ADR 0018) ([305836b](https://github.com/mokevnin/sphericon/commit/305836b0012a7bcf4dd4004ea30a7d1f1d89b544))
- **ratelimit:** rate limit /api and /mcp per Workspace ([0ff76a1](https://github.com/mokevnin/sphericon/commit/0ff76a1e9eadd3095fe578ef4899a3161df65f77))
- **ratelimit:** rate limit /collect and cap payload size ([0379086](https://github.com/mokevnin/sphericon/commit/0379086e0e3cb26b79ac2b88c7e764b1c4fad10a))
- **ratelimit:** rate limit public human endpoints per IP ([049de64](https://github.com/mokevnin/sphericon/commit/049de64d20192f39353918434583684cf7f561b7))
- **ratelimit:** tracking never refuses a recipient ([3bca8f7](https://github.com/mokevnin/sphericon/commit/3bca8f708d48a7205ef64163ba05b984f4190b1b))
- **segments:** migrate Segment create/edit to the resource form module ([8cf434b](https://github.com/mokevnin/sphericon/commit/8cf434ba8168752b751ae72a4c282a38c92543a3))
- **segments:** remove Segment type; a Segment is always a rule ([9466fa7](https://github.com/mokevnin/sphericon/commit/9466fa7615c98f8a7507f914373b05eca3adf924))
- send lock with broadcasts:send, automations:activate and mcp:send scopes ([2b0f37d](https://github.com/mokevnin/sphericon/commit/2b0f37dc637bd931c3e00442bf9ff78389d6a728))
- send rate limit on Integration with Deferral outcome ([6c9f75b](https://github.com/mokevnin/sphericon/commit/6c9f75baa83b67e8cbf49ae378becd7e56621d7e))
- **sending:** add sending domains with DKIM verification (ADR 0010 slice 1) ([d39b84c](https://github.com/mokevnin/sphericon/commit/d39b84c4b30941bd1ede58592c9c10db0fb4dce6))
- **sending:** double opt-in confirmation, slice 1 (ADR 0013) ([9ce2dead](https://github.com/mokevnin/sphericon/commit/9ce2ded91b10f0b70232e33eb6753177ea705ee6))
- **sending:** gate sending on a verified domain + notify on loss (ADR 0010 slice 3) ([b9f5c93](https://github.com/mokevnin/sphericon/commit/b9f5c933556bc06e5ef553bf3f1e69b0bf79cb7a))
- **sending:** RFC 8058 one-click unsubscribe (ADR 0012) ([0d10d33](https://github.com/mokevnin/sphericon/commit/0d10d332dc22cf33309866f081cc3deedff190b5))
- **sending:** sign outbound mail with native DKIM (ADR 0010 slice 2) ([de4ff7b](https://github.com/mokevnin/sphericon/commit/de4ff7b570479f9db448b67d3ee6f656c049b0d0))
- **sending:** trust seeded sending domains in dev so the send gate doesn't block local mail ([35fad76](https://github.com/mokevnin/sphericon/commit/35fad767a7b4c846b9b6647f597545345006715b))
- **sending:** workspace CAN-SPAM postal address in email footer ([4c575b0](https://github.com/mokevnin/sphericon/commit/4c575b085265d05b2b13981f7033bcf2ab792b34))
- **sendlimit:** discover SES send quota on save and hourly ([5a3c76a](https://github.com/mokevnin/sphericon/commit/5a3c76a846eec11536141a894d94c12d2d60b856))
- serve /metrics on an opt-in internal listener ([868b807](https://github.com/mokevnin/sphericon/commit/868b807073e5b5c22b52b14dc5bd237f7ffad0c4))
- **server:** serve /metrics on an opt-in internal listener ([214d391](https://github.com/mokevnin/sphericon/commit/214d391bf2fbb4d8af0e1a9070fabd25d12fd28f))
- **server:** serve /metrics on an opt-in internal listener ([e6ced4c](https://github.com/mokevnin/sphericon/commit/e6ced4c1711b214680d31ee098888a504ea9d19f))
- **site:** explicit null clears optional fields on Contact and Broadcast update ([a84ad67](https://github.com/mokevnin/sphericon/commit/a84ad67810005d5a5d997c21d8ff3443ca3103ae))
- **spa:** confirm and unsubscribe pages call the generated client ([d92e889](https://github.com/mokevnin/sphericon/commit/d92e88976af5fb93308933320caa2367c2f3497e))
- **spa:** explain 403 on token and OAuth consent actions ([2a746d3](https://github.com/mokevnin/sphericon/commit/2a746d3d5bb1589c9f5bfcdf7a49dfe75433e926))
- **suspension:** show the owner a banner when the workspace is suspended ([7670331](https://github.com/mokevnin/sphericon/commit/7670331e7bd879773cf505452263a1c361d0a369))
- **suspension:** workspace suspend CLI, owner notice, hold UI; fence outbound claims ([c9fb068](https://github.com/mokevnin/sphericon/commit/c9fb068bb85186aa7bc46a9f6c28872970d00921))
- **tags:** tags end to end with has-tag segment rule and MCP tools ([9e1ca94](https://github.com/mokevnin/sphericon/commit/9e1ca94db0c4ac2d921697686a1f9bed2a7a12eb))
- **telemetry:** OpenTelemetry traces + metrics ([78deb33](https://github.com/mokevnin/sphericon/commit/78deb3316967f9cbcba5402a79e416904907e695))
- **ui:** add erase and export actions to the contact view ([94b2235](https://github.com/mokevnin/sphericon/commit/94b22354443a013c20bed89d8ea28034114e449c))
- **ui:** warn when an Integration's provider send quota cannot be read ([71777a5](https://github.com/mokevnin/sphericon/commit/71777a5b757db13c2d137f3bfe9940f961e13057))
- workspace scoping through a generated scoped client (ADR 0017) ([87e9012](https://github.com/mokevnin/sphericon/commit/87e90124fe737e8d7f2e8b2ac361e819d95c4ffc)), closes [#78](https://github.com/mokevnin/sphericon/issues/78)
- **workspaces:** members UI, invite accept flow, and hardening ([86c0b1a](https://github.com/mokevnin/sphericon/commit/86c0b1aa2f63f766e6dedd1c8b11567b933f8049))
- **workspaces:** multi-user memberships and invitations ([fb1439d](https://github.com/mokevnin/sphericon/commit/fb1439db26afc7668be8cc99ce45fc97133eece4))

### Bug Fixes

- **api:** do not expose which members have a Second factor ([88d6ff9](https://github.com/mokevnin/sphericon/commit/88d6ff9450d5f8c7bb7d7288f1c10abff9220249))
- audit path list follows the suspension package ([09001c8](https://github.com/mokevnin/sphericon/commit/09001c8dddb3cafca71151190295b42088061d5e))
- **auth:** atomic per-address reset budget and uniform forgot-password work ([5b751b9](https://github.com/mokevnin/sphericon/commit/5b751b93d793fdb22dea1924a005547532ca5c7d))
- **auth:** harden the Second factor flows after the [#143](https://github.com/mokevnin/sphericon/issues/143) review ([678d06c](https://github.com/mokevnin/sphericon/commit/678d06ce4fda5865fec2816718dd903246ca7b05))
- **auth:** satisfy errcheck on the authtoken HMAC write ([b9d6330](https://github.com/mokevnin/sphericon/commit/b9d63301aaca9115f277ffc2e2cde35a0df8e2bb))
- **automations:** deleting an automation deletes its enrollments ([14e2766](https://github.com/mokevnin/sphericon/commit/14e2766db697ea3d032cfdf3f2e031d9ea69b77a))
- **broadcasts:** bind delayed send job to its schedule ([#77](https://github.com/mokevnin/sphericon/issues/77)) ([840c8f4](https://github.com/mokevnin/sphericon/commit/840c8f42fb40bd3bf9608f96c57cb86586af2461))
- **consent:** a failed consent write is a 5xx, a deleted workspace is a no-op ([87faaba](https://github.com/mokevnin/sphericon/commit/87faabad45e1594398663f68290508e71f228f39))
- **consent:** tell an expired confirmation link from an invalid one ([7a0e748](https://github.com/mokevnin/sphericon/commit/7a0e748fbd1bdb11386e9bf3419dbc18746104bc))
- **contacts:** adapt in-flight erasure to the operator-aware API after merge ([ace1f06](https://github.com/mokevnin/sphericon/commit/ace1f06803abaeda0336f2f8b753ec03da30798e))
- **contacts:** dedicated erase role check, shared export lookup and server-named download ([39f68ec](https://github.com/mokevnin/sphericon/commit/39f68ec586da9ba40f69cec8382362e4c1d5ef69))
- **contacts:** erasure clears queued webhook deliveries and keeps recipients_total consistent ([329ddb2](https://github.com/mokevnin/sphericon/commit/329ddb2ea41688824c64fd54b3f92684fb7e229f))
- count only awake recipients in a Deferral's backlog ([4bebbb1](https://github.com/mokevnin/sphericon/commit/4bebbb19b57bce6aaa981028a4e642b53b0e6645))
- **deps:** make realclientip-go a direct dependency (go mod tidy) ([a0e3d5d](https://github.com/mokevnin/sphericon/commit/a0e3d5d1a53e4d35bd8e9bf53cc414487c00ceb5))
- **dev:** per-instance Caddy admin and HTTP ports, stricter worktrees:gc ([aecad32](https://github.com/mokevnin/sphericon/commit/aecad32c81f400778d3d02b575070bf4bb131043))
- **dev:** use the host's global pnpm store instead of one inside the repo ([2c3f9c7](https://github.com/mokevnin/sphericon/commit/2c3f9c71fc5ee31c605b4a34eff24c038ae66a8a))
- **docs:** render the VitePress theme templates instead of raw placeholders ([2852fbe](https://github.com/mokevnin/sphericon/commit/2852fbeba5d8ef51cc1326feadc8847d6ab18881))
- **docs:** render the VitePress theme templates instead of raw placeholders ([048e82a](https://github.com/mokevnin/sphericon/commit/048e82a74867cb8be5220df21e2f338e3d735641))
- **e2e:** isolate metrics port, reuse app Accounts, share mail wait helper ([0ab63f9](https://github.com/mokevnin/sphericon/commit/0ab63f95320d36fb2783ae361c65abc3ae786a37))
- **e2e:** keep a cut-short poll from masking the inbox listing ([6bba9c2](https://github.com/mokevnin/sphericon/commit/6bba9c2d9371e62dfd8415eee449ae24b33c1fb1))
- **e2e:** keep RequireNone's lookup error off t while Never's condition runs ([4291e53](https://github.com/mokevnin/sphericon/commit/4291e534d146de096696eb53b4f34386fcdd242d))
- **ee:** mask the Operator identity in forwarded audit entries ([c7d16b7](https://github.com/mokevnin/sphericon/commit/c7d16b7cd84eae4566708c5b1647b142aee58a87))
- eventlog list tests follow the optional Event fields from main ([8a9832d](https://github.com/mokevnin/sphericon/commit/8a9832da020aca3af62edb530c3a2b9396c999f0))
- **external:** an explicit null on contact update clears the field ([fca1b72](https://github.com/mokevnin/sphericon/commit/fca1b7231f8c30ab207effc74470153cf94b50ba))
- **external:** complete the token scope enum and workspace-scope /api token management ([a872bc5](https://github.com/mokevnin/sphericon/commit/a872bc572699d75abba8f3f761cff462813bd710))
- **external:** publish ContactCreated for contacts created through /api ([9c24027](https://github.com/mokevnin/sphericon/commit/9c2402765730502f22df3fd431ca421f9cdb7219))
- **fixtures:** add missing invitations fixture ([7f5c01f](https://github.com/mokevnin/sphericon/commit/7f5c01f724cbeadde95a62b166a8822197dfe6d9))
- **fixtures:** drop the removed segments.type column from the Globex fixture ([86129b2](https://github.com/mokevnin/sphericon/commit/86129b257e9fcf37cf2aa5207db6b18aacb012fa))
- **fixtures:** register inviteHash template func for invitation fixtures ([5cde016](https://github.com/mokevnin/sphericon/commit/5cde016ca82bd66fbb701180b18705dfd5af71fb))
- **frontend:** address review findings for resource form module ([408be80](https://github.com/mokevnin/sphericon/commit/408be8017bfb62c703215e667efea5576496727b))
- harden the e2e Inbox and the app lifecycle after review ([b6b2a97](https://github.com/mokevnin/sphericon/commit/b6b2a97af80e53dbe0e894e3ef1f4571ca68015c))
- **logs:** drop email and phone from log statements ([1bd72ec](https://github.com/mokevnin/sphericon/commit/1bd72ecda899f6d1cd69c087b4f536166f504484))
- look through the metrics decorator for the quota reader; count both new tables ([97ccf16](https://github.com/mokevnin/sphericon/commit/97ccf16c3da4a9a517148edc1ec1fdfc39d8253a))
- **oauth:** consent and token management need owner or admin; validate RFC 8707 resource ([2d87867](https://github.com/mokevnin/sphericon/commit/2d8786715593b2e189a606be8017e72a7303a9e3))
- **ops:** address review findings on metrics, retention and migrations ([83b1bc4](https://github.com/mokevnin/sphericon/commit/83b1bc4dd20f584fee4964e9b6427b1c929da5e1))
- pace and estimate by the effective Send rate limit, provider quota included ([5e80a4d](https://github.com/mokevnin/sphericon/commit/5e80a4d76a4d92aad7bbd40da23b9ea4b2f41284))
- **ratelimit:** cap collect events before decoding, wait-aware recovery 429 ([f82bcca](https://github.com/mokevnin/sphericon/commit/f82bccaf47908ff8d196561582489a7da631adf1))
- refuse to start when the job queue cannot start ([4bcce5f](https://github.com/mokevnin/sphericon/commit/4bcce5f53016ba850f7310516284573354425eb1))
- scoped update Modify cannot assign workspace_id ([8914dfb](https://github.com/mokevnin/sphericon/commit/8914dfb1e4c171b933f0bb73058902325be86869))
- **security:** explicit SameSite=Lax and cross-origin protection on cookie APIs ([4e960b0](https://github.com/mokevnin/sphericon/commit/4e960b0b7ba9283bdd9c883b2fe230c08520ecc5))
- **segments:** make Segment definition non-nullable in the contract ([88d0dc0](https://github.com/mokevnin/sphericon/commit/88d0dc0c033af2b3aa16ecbf10d0b0943c0e6811))
- **server:** cap request body size and add read timeouts ([8ec54a9](https://github.com/mokevnin/sphericon/commit/8ec54a9e3cbca11ca5f447b6ee1e517800908a71))
- **site:** name and cover contact alias-key and custom-field clearing ([51d06ef](https://github.com/mokevnin/sphericon/commit/51d06ef229f99f8de93a49f52c44c3e1193fe733))
- **telemetry:** address review findings on the metrics listener ([9992f1b](https://github.com/mokevnin/sphericon/commit/9992f1b49e61478fd6b67cf648e1904e20dfd1df))
- transactional sends never defer; rename throttle vocabulary to busy; honest quota discovery response ([1e321c1](https://github.com/mokevnin/sphericon/commit/1e321c11a8e347122f1848e287f342a9a14638d1))
- **ui:** give each error toast a case-specific fallback message ([cad7cdd](https://github.com/mokevnin/sphericon/commit/cad7cdd221ff3d923531c71bad363d9830267187))
- **ui:** stop error toasts repeating the title as the message ([76f9593](https://github.com/mokevnin/sphericon/commit/76f959333abd588d5f80d0e3b2dd716b4313c6bf))

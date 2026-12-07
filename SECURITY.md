# Security Policy

Infinite Drive runs live networks that hold value. If you find a vulnerability,
report it privately, so that it can be fixed and deployed to the networks
before it is made public.

> **Do not open public issues, pull requests or discussions about security
> vulnerabilities.**

## Supported versions

| Version | Supported |
|---|---|
| Latest release (tag) | Yes |
| `main` branch | Yes |
| Older releases | No |

Report a vulnerability that can be reproduced on the latest release or on
`main`.

## Reporting a vulnerability

Use either channel:

- **GitHub:** [report a vulnerability privately](https://github.com/42chain/infinite/security/advisories/new)
  in this repository. Only the maintainers can see the report, and the fix can
  be prepared with you in a private fork.
- **Email:** [security@42chain.org](mailto:security@42chain.org).

Include:

- The affected version or commit, and the component (module, precompile,
  JSON-RPC, consensus, upgrade).
- Steps to reproduce it, ideally a proof of concept on a local node or devnet.
- Its impact: what an attacker can do, and under which conditions.

### Vulnerabilities in upstream code

Most of this repository is [Cosmos EVM](https://github.com/cosmos/evm), and the
chain also runs Cosmos SDK and CometBFT. You can report a vulnerability in that
code to us: we coordinate the fix with the upstream project. You may also report
it to the upstream project directly, following its own security policy.

## Disclosure process

1. We acknowledge your report within **3 business days**.
2. We assess it, keep you informed, and prepare the fix.
3. When the fix requires a network upgrade, the validators are notified
   privately first, so that the networks are upgraded before details are
   published.
4. Once the fix is deployed, we publish a security advisory in this repository.
   Disclosure happens within **90 days** of the report, unless we agree with you
   on a different date.

We credit reporters in the advisory, unless they prefer to remain anonymous.

## Rewards

A bug bounty is contemplated and is being voted on by the networks' governance.
Rewards and how they are assigned will be decided by governance, and this
section will be updated once they are defined.

## Guidelines for researchers

- Test only on a local node or a local devnet. Do not test against the live
  networks, their nodes or other people's funds.
- Do not go beyond what is needed to show the vulnerability: do not access,
  modify or destroy data that is not yours.
- Avoid degrading the networks or the experience of their users.
- Keep the vulnerability confidential until it is disclosed.

Following the industry's standard practice for coordinated disclosure (often
called *safe harbor*), research done in good faith under this policy is
welcome: the maintainers will not pursue or support legal action related to it,
and will work with you to understand, fix and disclose the issue.

## Out of scope

- Websites and documentation.
- RPC endpoints, nodes and services run by third parties.
- Issues that are already public or already reported.
- Denial of service by sheer volume of requests or transactions.
- Social engineering and physical attacks.

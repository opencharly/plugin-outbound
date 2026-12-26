# plugin-outbound

The capability type `outbound`: what a node reaches beyond its own networks.

## What it provides

- `type:outbound` — an entry of `need:` or `use:` that names the way out of a deployment to the internet.

## Use it

A repository that names the type declares this plugin in its `charly.yml`, unless its charly has the type built in:

```yaml
plugin:
  outbound: '@github.com/opencharly/plugin-outbound:<release>'
```

`<release>` is one of the [tags of this repository](https://github.com/opencharly/plugin-outbound/tags). Without the
declaration, `charly box validate` answers that no plugin serves the type.

A node then names it:

```yaml
mirror:
  description: Copies packages from the internet.
  need:
    outbound:
      internet: {}
```

- `internet` is the only word: the deployment reaches every address the host reaches.
- A pod, a virtual machine and a workload of a cluster reach nothing outside without this entry. They still serve their published ports, and still reach the networks they name with the type `network`.
- Under `need:`, the deployment does not start where the way out cannot be given. Under `use:`, it then starts without it.
- A machine that charly connects to as `local`, and an agent, reach what their host reaches. For them the entry only checks that the host reaches the internet.

`charly box validate`, run in the repository's root, checks how the entries are written.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-outbound/plugin-outbound/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.

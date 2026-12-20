# Running the examples

The examples share a pnpm workspace. With Node.js 24, pnpm 10, Go and
Make installed, run these commands from the repository root.

```sh
pnpm -C _examples install --frozen-lockfile
make -C _examples/hello dev
```

One install sets up every example. You can also run `make dev` in an
individual example directory. See each README for any required bindings
or credentials. The [browser example](browser) uses `pnpm run dev` and
[Pages Functions](pages-functions) uses Wrangler through its Makefile.

## Updating dependencies

Edit the catalog in [pnpm-workspace.yaml](pnpm-workspace.yaml) and run
`pnpm -C _examples install` from the repository root to refresh the shared
lockfile. Each Worker declares `cf` and `wrangler` with `catalog:` in its
own `package.json` so the CLI can find the local bundler.

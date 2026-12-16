# Networks

Here contains the files required for automated deployment of either local or remote testnets.

Install Docker with Compose, then run the following commands from the repository root.

To start a four-node local testnet:

```bash
make localnet-start
```

To stop it:

```bash
make localnet-stop
```

The image bundles only the x86_64 wasmvm library. On arm64 hosts, such as
Apple Silicon, build and run it under amd64 emulation:

```bash
DOCKER_DEFAULT_PLATFORM=linux/amd64 make localnet-start
```

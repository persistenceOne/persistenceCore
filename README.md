# persistenceCore

[![LoC](https://tokei.rs/b1/github/persistenceOne/persistenceCore)](https://github.com/persistenceOne/persistenceCore)

This project implements an application for the Persistence Core chain that all the other chains in the ecosystem connect
to as a raised and open moderator for interoperability, shared security, and as a gateway to other ecosystems and
chains.

## Talk to us!

* [Twitter](https://twitter.com/PersistenceOne)
* [Telegram](https://t.me/PersistenceOneChat)
* [Discord](https://discord.com/channels/796174129077813248)

## Hardware Requirements

* **Minimal**
    * 1 GB RAM
    * 25 GB HDD
    * 1.4 GHz CPU
* **Recommended**
    * 2 GB RAM
    * 100 GB HDD
    * 2.0 GHz x2 CPU

> NOTE: SSDs have limited TBW before non-catastrophic data errors. Running a full node requires a TB+ writes per day,
> causing rapid deterioration of SSDs over HDDs of comparable quality.

## Operating System

* Linux/Windows/MacOS(x86)
* **Recommended**
    * Linux(x86_64)

## Installation Steps

For core-1, use the **v16.2.0** release tag. Operators already running the official v16.2.0-rc.2 binary have completed this upgrade and do not need to reinstall.

The module requires Go 1.25.0 or later and specifies [Go 1.26.11](https://go.dev/dl/), the toolchain used for the Linux release builds. Install Git, GNU Make and a C toolchain before building.

### Build from source

```sh
git clone https://github.com/persistenceOne/persistenceCore.git
cd persistenceCore
git checkout --detach v16.2.0
make build
./bin/persistenceCore version
```

The version command should print `v16.2.0`. To install the command in your Go binary directory, run `make install` and ensure that directory is on your `PATH`.

### Generate keys

`persistenceCore keys add [key_name]`

or

`persistenceCore keys add [key_name] --recover` to regenerate keys with
your [BIP39](https://github.com/bitcoin/bips/tree/master/bip-0039) mnemonic

### Connect to a chain and start node

* [Install](#installation-steps) persistenceCore application
* Initialize node

```shell
persistenceCore init [NODE_NAME]
```

* Replace `${HOME}/.persistenceCore/config/genesis.json` with the genesis file of the chain.
* Add `persistent_peers` or `seeds` in `${HOME}/.persistenceCore/config/config.toml`
* Start node

```shell
persistenceCore start
```

### Initialize a new chain and start node

* Initialize: `persistenceCore init [node_name] --chain-id [chain_name]`
* Add key for genesis account `persistenceCore keys add [genesis_key_name]`
* Add genesis account `persistenceCore add-genesis-account [genesis_key_name] 10000000000000000000stake`
* Create a validator at genesis `persistenceCore gentx [genesis_key_name] 10000000stake --chain-id [chain_name]`
* Collect genesis transactions `persistenceCore collect-gentxs`
* Start node `persistenceCore start`
* To start rest server set `enable=true` in `config/app.toml` under `[api]` and restart the chain

### Ledger Support

> NOTE: *If you are using Cosmos Ledger app*: Persistence uses coin-type 750; generating keys through this method below
> will create keys with coin-type 118(cosmos) and will only be supported by CLI and not by current or future wallets.

* Install the Persistence application on the Ledger
  device. [ref](https://github.com/persistenceOne/persistenceCore/blob/main/docs/resources/Ledger.md#install-the-persistence-ledger-application)
* Connect the Ledger device to a system with persistenceCore binary and open the Persistence application on it.
* Add key

```shell
persistenceCore keys add [key_name] --ledger
```

* Sign transaction

```shell
persistenceCore tx [transaction parameters] --ledger
```

### Reset chain

```shell
rm -rf ~/.persistenceCore
```

### Shutdown node

```shell
killall persistenceCore
```

### Check version

```shell
persistenceCore version
```

## Test-nets

* [test-core-2](https://github.com/persistenceOne/genesisTransactions/tree/master/test-core-2)

## Main-net

* [core-1](https://github.com/persistenceOne/genesisTransactions/tree/master/core-1)

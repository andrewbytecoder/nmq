



```text
nmq-deploy/
|-- bin/
|   |-- nmq
|   |-- nmqctl
|   |-- rqlite
|   `-- rqlited
|-- config/nmq.yaml
`-- systemctl/
    |-- nmq.service.tmpl
    `-- rqlite@.service.tmpl
```

`nmqctl install nmq` installs `nmq`, `nmqctl`, `rqlite`, and `rqlited` into
`/home/nmq/bin` and persists `rqlite@.service.tmpl` under
`/home/nmq/systemctl`. NMQ can then distribute and start rqlite as `root` on
other nodes during ConfigEnv; no separate rqlite system user is created.
Without SSH options it installs locally; `--ssh-host`, `--ssh-user`, and an
SSH password or key install on one remote host. Later invocations use
`/home/nmq/bin/nmq` and `/home/nmq/bin/nmqctl` as their default binary sources.

`nmqctl install rqlite` installs `rqlite` and `rqlited` into `/home/nmq/bin`.
No address, or one address such as `:4001;:4002`, always creates one local
instance. Later invocations use those installed binaries by default. A
multi-node cluster requires one explicit IP per node plus SSH users and
passwords, for example:

- `--mode install` is the default and is used by ConfigEnv. It stops the node
  service, removes its existing `data/nN` directory, and creates a clean one.
- `--mode update` preserves an existing `data/nN` directory and creates it only
  when absent.

The systemd unit does not create node data directories; this policy belongs to
`nmqctl` so install and update cannot silently use the wrong behavior.

```bash
nmqctl install rqlite \
  --address '10.0.0.1:4001;:4002,10.0.0.2:4001;:4002' \
  --ssh-user root --ssh-password secret
```

After the GUI's own installer has prepared `/home/gui/nginx` and
`/usr/lib/systemd/system/nginx.service`, synchronize them to another machine:

```bash
nmqctl install gui \
  --ssh-host 10.0.0.2 \
  --ssh-user root \
  --ssh-password secret
```

Upgrade NMQ and rqlite binaries without replacing NMQ configuration or systemd
units. Repeat `--ssh-host` for every master and for any additional Node that
hosts a rqlite instance; all targets are preflighted and staged before any
service is stopped:

```bash
./bin/nmqctl upgrade nmq \
  --script-dir "$PWD" \
  --ssh-host 10.0.0.1 \
  --ssh-host 10.0.0.2 \
  --ssh-user root \
  --ssh-password secret
```

Upgrade GUI after the new local `/home/gui/nginx` tree has been prepared. Each
master's existing `conf` directory is backed up before nginx is stopped and is
restored after the new tree is activated:

```bash
nmqctl upgrade gui \
  --ssh-host 10.0.0.1 \
  --ssh-host 10.0.0.2 \
  --ssh-user root \
  --ssh-password secret
```

Without `--ssh-host`, either upgrade command operates on the local machine.


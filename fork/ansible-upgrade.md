# Upgrading the production Databasus to `feature/dashboard-port` with Ansible

Instructions for a Claude session that updates the user's production Databasus through their Ansible project. Read all of it before changing anything. The concerns in the last section are open questions to settle with the user, not details.

## What is being deployed

| | Currently running | Target |
|---|---|---|
| Branch on the fork | `feature/dashboard` | `feature/dashboard-port` |
| Upstream base | v3.61.0 | v3.81.0 |
| Source | `https://github.com/davidmgvaz/databasus` | same |

`feature/dashboard-port` is upstream v3.81.0 plus the user's workspace dashboard and storage space forecast. Upstream declined the dashboard, so **no official image contains it**. The image must be built from the fork. Pulling `databasus/databasus` would run Databasus without the dashboard.

The image:

- serves the app on port `4005`;
- keeps everything in the `/databasus-data` volume: the internal PostgreSQL database, the master key `secret.key`, and the files of local storages;
- applies database migrations by itself at startup;
- reports its health with `databasus healthcheck` and its version at `GET /api/v1/system/version`.

## Rules for this task

- **Ask the user before every step that touches the production server.** Reading the playbook, inventory and variables needs no approval. Running a play does.
- Run every play with `--check --diff` first and show the user the result.
- Never print, copy into the conversation, or commit `secret.key`, vault values or other credentials. Do not decrypt Ansible Vault files.
- Pin the image to a fixed tag, such as `3.81.0-dashboard`. Never deploy `latest`.
- Keep the image the server runs now. It is the only way back.
- Stop and ask if anything differs from what this document expects.

## Steps

### 1. Learn the current deployment

Read the playbook, its roles, the inventory and the variables, then report to the user:

- whether Databasus runs with `docker run`, Docker Compose, or another way, and its container name;
- the image and tag it runs, and where that image comes from;
- where `/databasus-data` lives on the host, and its size;
- the server's CPU architecture (`uname -m`): `x86_64` needs a `linux/amd64` image, `aarch64` needs `linux/arm64`;
- whether anything updates images automatically, such as Watchtower or a `pull: always` task.

### 2. Settle the open questions

Go through [Concerns](#concerns) with the user, and get their decisions on concerns 1 to 4 before preparing anything.

### 3. Build the image

Build from the pushed branch, never from uncommitted files:

```sh
git clone --branch feature/dashboard-port https://github.com/davidmgvaz/databasus.git
cd databasus
docker build --build-arg APP_VERSION=3.81.0-dashboard --tag databasus-dashboard:3.81.0-dashboard .
```

Where to build is the user's choice, see concern 4. Building on Docker Desktop on the user's Mac fails while a leftover `backend/swagger/` folder exists. That folder is now deleted, but check again if the build stops at `go mod tidy -diff`.

### 4. Back up before the upgrade

With the user's approval, in a planned maintenance window:

1. Make sure the master key is saved somewhere other than the server. The user should already have it from Databasus's first-visit prompt. Do not read it yourself.
2. Stop the Databasus container, so the copy of the internal database is consistent.
3. Copy the whole data directory, keeping ownership and permissions (`tar --numeric-owner -cpf` or `rsync -aHAX`), to a place off the Databasus volume.
4. Record the old image's ID and tag.

### 5. Rehearse on a copy

Concern 1 explains why. Restore the copy from step 4 on a separate machine, run the new image against it, and check it as in step 7. Only then upgrade production.

### 6. Upgrade

Change the playbook to run the new image with the same volume, ports, environment and restart policy. Show the user `--check --diff`, then apply it with their approval.

### 7. Check the result

- The log shows `database migrations completed successfully` and no error.
- `docker inspect --format '{{.State.Health.Status}}'` reports `healthy`.
- `GET /api/v1/system/version` returns `3.81.0-dashboard`.
- After sign-in, the app opens on the dashboard. Every database appears with its backups, and every storage with its space.
- The next scheduled backup of each database succeeds.

### 8. If it fails

Migrations cannot be reversed. To go back:

1. Stop the new container.
2. Replace the data directory with the copy from step 4.
3. Start the **old image**.

Backups taken after the upgrade are lost with this rollback, see concern 6.

## Concerns

1. **The upgrade jumps 20 releases, from v3.61.0 to v3.81.0.** Upstream's upgrade test only covers the previous release. Between these versions, upstream moved the backend into modules, reworked physical backups, storages and secrets, and added many migrations. The port's tests covered an empty database, the dashboard's own tables when upgraded from the old fork, and fresh test data. Nobody has upgraded a real v3.61.0-based database to this branch. Rehearsing on a copy (step 5) is the only real test.
2. **The upgrade is one-way.** Some migrations refuse to roll back, and the old image cannot run against the upgraded database. The backup in step 4 is the only way back.
3. **Google Drive and rclone storages block the upgrade.** The migrations stop with an error if either still exists. The user plans to use only local storage, but confirm that the production instance holds no such storage, and delete any **while still on the old version**. A backup that only exists in such a storage becomes unreachable, so make sure nothing still needed lives only there.
4. **Who builds the image.** The image is not on a public registry, so something has to build it, and the build needs several GB of memory and network access to Docker Hub, npm and Go modules. Options:
   - on the server itself, if it has the memory to spare;
   - in the user's development VM, then `docker save | ssh server docker load`, if the server matches the VM's `arm64` architecture;
   - a private registry, such as GitHub Container Registry, with `docker buildx` for the server's architecture.

   Building for another architecture than the builder's needs QEMU emulation and is slow. Ask the user which they prefer.
5. **Automatic updates would replace the custom image.** Watchtower, or a task that pulls `databasus/databasus:latest`, would quietly swap in an image without the dashboard. Disable them for this container.
6. **The copy of the data directory includes local storage files.** Local storages write their backup files into `/databasus-data`. The copy may therefore be large, and a rollback also replaces those files with their state before the upgrade, so backups made after the upgrade are lost. Check the size before step 4 and choose the window with that in mind.
7. **The new version backs Databasus itself up by default.** Upstream added backups of Databasus's own database, sent to every storage. With only local storage, those copies land on the same server they are meant to protect. Tell the user and let them choose in **Databasus settings → Databasus backups**.
8. **New first-visit prompts.** After the upgrade, the first admin is asked again to choose a language, save the master key and read about recovery. This is expected, not a failure.
9. **Not verified:** reading free space from a real NAS storage, the backup and restore suites of each database engine, and MongoDB 9.0 on Linux kernels from 6.19 onwards, which refuses to start there.
10. **Downtime.** The container is stopped during the backup and while migrations run. Scheduled backups that fall in the window are missed. Pick a quiet time and tell the people who rely on the backups.

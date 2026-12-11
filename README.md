# nxs-backup (fork)

**Nxs-backup** is a tool for creating and delivering backups, rotating them locally and on remote storage, and is compatible with
GNU/Linux distributions.

## Introduction

> [!NOTE]
> Some configuration options have been **changed**, including job type names, so please check the updated [documentation pages](https://github.com/uralm1/nxs-backup/tree/my/docs).

### Features

- Full data backup
  - File backups:
    - Backups of individual files
  - Database backups:
    - Logical backups of MySQL/Percona (5.7/8.0/8.4/_all versions_)
    - Logical backups of MariaDB (10-12/_all versions_)
    - Physical backups using Xtrabackup (2.4/8.0) for MySQL/Percona (5.7/8.0/8.4/_all versions_)
    - Physical backups using MariaDB-backup for MariaDB (10-12/_all versions_)
    - Logical backups of PostgreSQL (9-18/_all versions_)
    - Physical backups using Basebackups for PostgreSQL (9-18/_all versions_)
    - Backups of MongoDB (4.0-8.0/_all versions_)
    - Backups of Redis (_all versions_)
  - Support for user-defined scripts that extend functionality
- Upload backups to and manage them on remote storage:
  - S3 (Simple Storage Service, which provides object storage through a web interface; supported by cloud providers such as AWS and GCP)
  - SSH (SFTP)
  - FTP
  - CIFS (SMB)
  - NFS
  - WebDAV
- Fine-tune the database backup process with additional optimization options
- Notifications about backup process events via email and webhooks
- Collect, export, and store metrics in a Prometheus-compatible format
- Resource consumption limits:
  - CPU usage
  - local disk I/O rate
  - remote storage I/O rate

## Quickstart
  
### Local installation (dedicated computer or virtual machine)

- To install nxs-backup, download and unpack the archive for your CPU architecture.
  ```sh
  curl -L https://github.com/uralm1/nxs-backup/releases/latest/download/ural-nxs-backup-amd64.tar.gz -o /tmp/nxs-backup.tar.gz
  tar xf /tmp/nxs-backup.tar.gz -C /tmp
  sudo mv /tmp/nxs-backup /usr/sbin/nxs-backup
  sudo chown root:root /usr/sbin/nxs-backup
  ```
> [!NOTE]
> If you need a specific version of nxs-backup or a different architecture, you can find it on [releases page](https://github.com/uralm1/nxs-backup/releases).
- Check that the installation was successful:
  ```sh
  sudo nxs-backup --version
  ```
- Generate configuration files as described [here](https://github.com/uralm1/nxs-backup/tree/my/docs/2_Configuration.md), or update
  the provided `nxs-backup.yml` and job configuration files in the `conf.d` directory with your parameters (see [docs](https://github.com/uralm1/nxs-backup/tree/my/docs/3.1_Usage.md) for details).
- To start nxs-backup jobs, run:
  ```sh
  sudo nxs-backup start
  ```

### Docker-compose

> [!NOTE]
> There are no prebuilt docker images for this fork yet; you will need to build them yourself.  
- Go to Docker Compose directory
  ```sh
  cd nxs-backup/.deploy/docker-compose/
  ```
- Update the `nxs-backup.yml` file with your parameters (see [docs](https://github.com/uralm1/nxs-backup/tree/my/docs/3.1_Usage.md) for details).
- Launch nxs-backup with the command:
  ```sh
  docker compose up -d --pull
  ```

### Kubernetes

- Go to Kubernetes directory
  ```sh
  cd nxs-backup/.deploy/kubernetes/
  ```
- Install [nxs-universal-chart](https://github.com/nixys/nxs-universal-chart) (`Helm 3` is required):
  ```sh
  helm repo add nixys https://registry.nixys.io/chartrepo/public
  ```
- Find examples of Helm values [here](/docs/example/kubernetes/README.md).
- Fill in your `values.yaml` with the appropriate nxs-backup [configs](https://github.com/uralm1/nxs-backup/tree/my/docs/3.1_Usage.md).
- Launch nxs-backup with the command:
  ```sh
  helm -n $NAMESPACE_SERVICE_NAME install nxs-backup nixys/nxs-universal-chart -f values.yaml
  ```
  where `$NAMESPACE_SERVICE_NAME` is the namespace in which to back up your data.

## License

nxs-backup is released under the [Apache-2.0 license](LICENSE).

[tg-news-url]: https://t.me/nxs_backup
[tg-chat-url]: https://t.me/nxs_backup_chat

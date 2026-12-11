## 1. Features

The following is a list of the main features that nxs-backup provides.

- Full data backup
  - File backups
  - Database backups:
    - Logical backups of MySQL/Percona (5.7, 8.0, 8.4/ all versions)
    - Logical backups of MariaDB (10, 11/all versions)
    - Physical backups using XtraBackup (2.4 and 8.0) for MySQL/Percona (5.7, 8.0, 8.4/all versions)
    - Physical backups using MariaDB-backup for MariaDB (10, 11, 12/all  versions)
    - Logical backups of PostgreSQL (9–18/all versions)
    - Physical backups using Basebackups for PostgreSQL (9–18/all versions)
    - Backups of MongoDB (4.0–8.0/all versions)
    - Backups of Redis (all versions)
  - Support for user-defined scripts to extend functionality
- Upload and manage backups in remote storage:
  - S3 (Simple Storage Service, which provides object storage through a web interface; supported by cloud providers such as AWS and GCP)
  - SSH (SFTP)
  - FTP
  - CIFS (SMB)
  - NFS
  - WebDAV
- Notifications via email and webhooks about events in the backup process
- Collect, export, and save metrics in a Prometheus-compatible format
- Limiting resource consumption:
  - CPU usage
  - Disk I/O rate
  - Remote storage throughput
## 2. How to Configure

After installing nxs-backup on a server, you need to generate a configuration because the configuration file does not appear automatically.
The nxs-backup configuration files are located in the `/etc/nxs-backup/` directory by default.
The basic configuration includes only the main configuration file `nxs-backup.yml` and an empty `conf.d` subdirectory, where job description files should be stored (one file per job).
If the main configuration file does not exist, you will be prompted to create it on first startup.
All configuration files are in YAML format.

This is an example of an empty main configuration:

`/etc/nxs-backup/nxs-backup.yml`
```yaml
server_name: localhost
project_name: My Best Project

loglevel: info

notifications:
  mail:
    enabled: false
  webhooks: []
storage_connections: []
jobs: []
include_job_configs: [ "conf.d/*.yml" ]
```

You can generate a configuration file by running nxs-backup with the `generate` command and the following options:

1. Backup type: `-T [--backup-type]` (required; the backup type).

Available backup types:
- files;
- incr_files;
- mysql;
- mysql_xtrabackup;
- mariadb_backup;
- postgresql;
- postgresql_basebackup;
- mongodb;
- redis;
- external.

2. Storage: `-S [--storage-types]` (optional; a space-separated list of storages in the format `<storage_name>=<storage_type>`).

Available remote storage types:
- s3;
- scp;
- sftp;
- smb;
- nfs;
- ftp;
- webdav.

3. Output: `-O [--out-path]` (optional; the path where the generated configuration should be saved).

This will generate a configuration file for the job and output the details.

For example, the following command will create an empty MySQL backup job configuration file at `/etc/nxs-backup/conf.d/mysql.yml` and add two remote storage connection parameters to the main configuration:
```sh
$ sudo nxs-backup generate -T mysql -S aws=s3 dumps=scp
nxs-backup: Successfully generated '/etc/nxs-backup/conf.d/mysql.yml' configuration file!
```

Instead of generating configuration files, you can use the empty configuration files provided here.

The next step is to fill in the generated configuration files. For details, see [[Usage]].

**Testing the Configuration**

You can verify that the configuration is correct by running nxs-backup with the `-t` option.

The program will process all configuration files, display error messages if any errors are found, and then exit:
```sh
$ sudo nxs-backup -t
The configuration is correct.
```

If the main configuration file is located at another path, you can specify it with the optional parameter `-c/--config` (the path to the main configuration file).

To run nxs-backup on a regular schedule, you must add a call to nxs-backup in your **crontab** or **cron.d**.

This is an example of a cron file that defines rules for the cron daemon to run nxs-backup on a schedule.

`/etc/cron.d/nxs-backup`
```crontab
0 2 * * *       root    /usr/sbin/nxs-backup start all
```
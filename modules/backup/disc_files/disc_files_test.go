package disc_files

import (
	"fmt"
	"testing"

	"github.com/uralm1/nxs-backup/interfaces"
	"github.com/uralm1/nxs-backup/modules/metrics"
)

func TestInit(t *testing.T) {
	//create JobParams structure
	var sources []SourceParams
	sources = append(sources, SourceParams{
		Name:        "test_source",
		Targets:     []string{"/tmp/*", "/home/test/bbb"},
		Excludes:    []string{},
		Gzip:        true,
		SaveAbsPath: false,
	})

	var storages interfaces.Storages

	metrics_data_ptr := metrics.InitData(
		metrics.DataOpts{
			Project:             "ProjectName",
			Server:              "ServerName",
			MetricsFile:         "Server.Metrics.FilePath",
			Enabled:             false,
			NewVersionAvailable: 0,
		},
	)

	jp := JobParams{
		Name:             "test",
		TmpDir:           "/home/test/tmp",
		NeedToMakeBackup: true,
		SafeRotation:     false,
		DeferredCopying:  false,
		DiskRateLimit:    0,
		Storages:         storages,
		Sources:          sources,
		Metrics:          metrics_data_ptr,
	}

	fmt.Println(jp)

	job, err := Init(jp)
	if err != nil {
		t.Fatalf("Init error: %v", err)
	}

	fmt.Println(job)

	if job.GetName() != "test" {
		t.Error("Unexpected job name")
	}

}

package disc_files

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/uralm1/nxs-backup/interfaces"
	"github.com/uralm1/nxs-backup/modules/metrics"
)

func TestInit(t *testing.T) {
	dir := t.TempDir()
	for i := 1; i <= 3; i++ {
		path := filepath.Join(dir, fmt.Sprintf("file%d.asd", i))
		if err := os.WriteFile(path, []byte("testdata"), 0644); err != nil {
			t.Fatalf("Can't create test file %s: %v", path, err)
		}
	}

	//create JobParams structure
	var sources []SourceParams
	sources = append(sources, SourceParams{
		Name:    "test_source",
		Targets: []string{filepath.Join(dir, "*.asd")},
		//Targets: []string{dir, "/tmp/*/001/*.asd"},
		//Targets: []string{"/tmp/*", "/home/test/bbb"},
		Excludes:    []string{filepath.Join(dir, "file2.asd")},
		Gzip:        true,
		SaveAbsPath: false,
	})

	var storages interfaces.Storages

	metrics_data_ptr := metrics.InitData(metrics.DataOpts{
		Project:             "ProjectName",
		Server:              "ServerName",
		MetricsFile:         "Server.Metrics.FilePath",
		Enabled:             false,
		NewVersionAvailable: 0,
	})

	job, err := Init(JobParams{
		Name:             "test",
		TmpDir:           "/home/test/tmp",
		NeedToMakeBackup: true,
		SafeRotation:     false,
		DeferredCopying:  false,
		DiskRateLimit:    0,
		Storages:         storages,
		Sources:          sources,
		Metrics:          metrics_data_ptr,
	})

	if err != nil {
		t.Fatalf("Init error: %v", err)
	}

	if job.GetName() != "test" {
		t.Error("Unexpected job name")
	}
	if job.GetType() != "files" {
		t.Error("Job type must be 'files'")
	}

	//fmt.Println(job.GetTargetOfsList()) //[]string - массив индексов-ключей для targets
	keys := job.GetTargetOfsList()
	for _, want := range []string{"file1.asd", "file3.asd"} {
		found := false
		for _, got := range keys {
			if strings.HasSuffix(got, want) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Want: %s in target ofs", want)
			break
		}
	}

	//JobTargets map[string]TargetsOnStorages, где TargetsOnStorages map[string](struct {List []string, ListErr error})
	//fmt.Println(job.ListBackups())
	//keys1 := job.ListBackups()
	//for k := range keys1 {
	//	fmt.Println(k)
	//}

}

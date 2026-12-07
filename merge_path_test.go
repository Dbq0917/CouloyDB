package CouloyDB

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Kirov7/CouloyDB/public"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMergePathIsInsideDataDir(t *testing.T) {
	root := t.TempDir()
	dataDir := filepath.Join(root, "nested", "data")
	configuredPath := filepath.Join(root, "nested", "..", "nested", "data") + string(os.PathSeparator)

	options := DefaultOptions()
	options.DirPath = configuredPath
	options.SyncWrites = false

	db, err := NewCouloyDB(options)
	require.NoError(t, err)
	defer func() {
		require.NoError(t, db.Close())
	}()

	assert.Equal(t, dataDir, db.options.DirPath)
	assert.Equal(t, filepath.Join(dataDir, public.MergeDirName), db.getMergePath())
}

func TestMergeKeepsAllDataInsideDataDir(t *testing.T) {
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")

	options := DefaultOptions()
	options.DirPath = dataDir + string(os.PathSeparator)
	options.DataFileSize = 256
	options.SyncWrites = false

	db, err := NewCouloyDB(options)
	require.NoError(t, err)

	keys := [][]byte{[]byte("alpha"), []byte("beta"), []byte("gamma")}
	latest := make(map[string][]byte)
	for i := 0; i < 20; i++ {
		key := keys[i%len(keys)]
		value := []byte{byte(i), byte(i + 1), byte(i + 2)}
		require.NoError(t, db.Put(key, value))
		latest[string(key)] = value
	}

	require.NoError(t, db.Merge())
	assert.DirExists(t, filepath.Join(dataDir, public.MergeDirName))
	assert.NoDirExists(t, dataDir+public.MergeDirName)

	require.NoError(t, db.Close())

	for cycle := 0; cycle < 2; cycle++ {
		db, err = NewCouloyDB(options)
		require.NoError(t, err)

		for key, want := range latest {
			got, err := db.Get([]byte(key))
			require.NoError(t, err)
			assert.Equal(t, want, got)
		}

		if cycle == 0 {
			require.NoError(t, db.Merge())
		}
		require.NoError(t, db.Close())
	}
}

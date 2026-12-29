package cmd

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDeleteHandler_RemovesEbookFile(t *testing.T) {
	tmpDir := t.TempDir()

	ebookDir := filepath.Join(tmpDir, "ebook")
	require.NoError(t, os.MkdirAll(ebookDir, 0o755))
	ebookPath := filepath.Join(ebookDir, "1.epub")
	require.NoError(t, os.WriteFile(ebookPath, []byte("fake epub"), 0o644))

	rootCmd := ShioriCmd()
	rootCmd.SetArgs([]string{"delete", "1", "--yes", "--storage-directory", tmpDir})
	rootCmd.SetOut(io.Discard)
	rootCmd.SetErr(io.Discard)

	require.NoError(t, rootCmd.Execute())

	_, err := os.Stat(ebookPath)
	require.True(t, os.IsNotExist(err), "expected the ebook file to be removed after delete")
}

func TestDeleteHandler_RemovesEbookFolderWhenDeletingAll(t *testing.T) {
	tmpDir := t.TempDir()

	ebookDir := filepath.Join(tmpDir, "ebook")
	require.NoError(t, os.MkdirAll(ebookDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(ebookDir, "1.epub"), []byte("fake epub"), 0o644))

	rootCmd := ShioriCmd()
	rootCmd.SetArgs([]string{"delete", "--yes", "--storage-directory", tmpDir})
	rootCmd.SetOut(io.Discard)
	rootCmd.SetErr(io.Discard)

	require.NoError(t, rootCmd.Execute())

	_, err := os.Stat(ebookDir)
	require.True(t, os.IsNotExist(err), "expected the ebook folder to be removed after deleting all bookmarks")
}

func TestDeleteHandler_NoEbookFileIsNotAnError(t *testing.T) {
	tmpDir := t.TempDir()

	rootCmd := ShioriCmd()
	rootCmd.SetArgs([]string{"delete", "42", "--yes", "--storage-directory", tmpDir})
	rootCmd.SetOut(io.Discard)
	rootCmd.SetErr(io.Discard)

	require.NoError(t, rootCmd.Execute())
}

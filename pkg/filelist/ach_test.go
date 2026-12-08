package filelist

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func readTestdataACH(t *testing.T, name string) *ACHFile {
	t.Helper()

	bs, err := os.ReadFile(filepath.Join("..", "..", "testdata", name))
	require.NoError(t, err)

	doc, err := parseACH(name, bytes.NewReader(bs))
	require.NoError(t, err)

	file, ok := doc.(*ACHFile)
	require.True(t, ok)
	return file
}

func TestACHFileMetadata_ReturnCodes(t *testing.T) {
	md := readTestdataACH(t, "return-WEB.ach").Metadata()

	require.Equal(t, map[string]string{
		"Return R01": "Insufficient Funds: Available balance is not sufficient to cover the dollar value of the debit entry",
		"Return R03": "No Account/Unable to Locate Account: Account number structure is valid and passes editing process, but does not correspond to individual or is not an open account",
	}, md)
}

func TestACHFileMetadata_CorrectionCodes(t *testing.T) {
	md := readTestdataACH(t, "cor-example.ach").Metadata()

	require.Equal(t, map[string]string{
		"Correction C01": "Incorrect bank account number: Bank account number incorrect or formatted incorrectly",
	}, md)
}

func TestACHFileMetadata_UnknownCodes(t *testing.T) {
	returns := readTestdataACH(t, "return-WEB.ach")
	returns.File.Batches[0].GetEntries()[0].Addenda99.ReturnCode = "R00"
	md := returns.Metadata()
	require.Equal(t, "unknown code", md["Return R00"])
	require.Contains(t, md["Return R03"], "No Account/Unable to Locate Account")

	corrections := readTestdataACH(t, "cor-example.ach")
	corrections.File.Batches[0].GetEntries()[0].Addenda98.ChangeCode = "C00"
	require.Equal(t, map[string]string{"Correction C00": "unknown code"}, corrections.Metadata())
}

func TestACHFileMetadata_NoAddenda(t *testing.T) {
	require.Empty(t, readTestdataACH(t, "ppd-debit.ach").Metadata())
	require.Nil(t, (&ACHFile{}).Metadata())
	require.Nil(t, (*ACHFile)(nil).Metadata())
}

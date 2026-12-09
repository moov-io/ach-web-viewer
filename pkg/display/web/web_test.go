package web

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/moov-io/ach"
	"github.com/moov-io/ach-web-viewer/pkg/filelist"
	"github.com/moov-io/ach-web-viewer/pkg/service"
	"github.com/stretchr/testify/require"
)

func TestContents_AckReport(t *testing.T) {
	parsed := readTestdata(t, "fedach", "ACHFAHK673960043AIN202605261654134.ack")

	var buf bytes.Buffer
	err := Contents(&buf, &service.DisplayConfig{Format: "human-readable"}, parsed)
	require.NoError(t, err)

	out := buf.String()
	require.Contains(t, out, "Type:     ACK (FAHK - Acknowledgement of ACH File Deposits)")
	require.Contains(t, out, "ORIGINAL FILE")
	require.Contains(t, out, "1 batches, 1 entries")
	require.Contains(t, out, "0.00 debits, 321.45 credits")
	require.Contains(t, out, "FILE ERRORS:")
	require.Contains(t, out, "TH145-SENDING ELECTRONIC CONNECTION OWNER")
	require.Contains(t, out, "FH239-INVALID SENDING POINT NOT AUTHORIZED")
	require.Contains(t, out, "BATCH ERRORS:")
	require.Contains(t, out, "BH232-INVALID ORIGINATING DFI IDENTIFICATION")
	require.Contains(t, out, "=== Reconstructed Visual Lines ===")
	require.Contains(t, out, "ACKNOWLEDGEMENT OF ACH FILE DEPOSITS")
}

func TestContents_AckReport_Accepted(t *testing.T) {
	parsed := readTestdata(t, "fedach", "ACHFAHK673960043AIN202608121534803.ack")

	var buf bytes.Buffer
	err := Contents(&buf, &service.DisplayConfig{}, parsed)
	require.NoError(t, err)

	out := buf.String()
	require.Contains(t, out, "ACK (FAHK - Acknowledgement of ACH File Deposits)")
	require.NotContains(t, out, "FILE ERRORS:")
	require.NotContains(t, out, "BATCH ERRORS:")
	require.Contains(t, out, "=== Reconstructed Visual Lines ===")
}

func TestContents_ACHFile(t *testing.T) {
	parsed := readTestdata(t, "ppd-debit.ach")

	var buf bytes.Buffer
	err := Contents(&buf, &service.DisplayConfig{Format: "human-readable"}, parsed)
	require.NoError(t, err)
	require.Contains(t, buf.String(), "Origin")
	require.Contains(t, buf.String(), "BatchNumber")
	require.NotContains(t, buf.String(), `class="ach-code"`)
}

func TestContents_ReturnCodeHover(t *testing.T) {
	parsed := readTestdata(t, "return-WEB.ach")

	var buf bytes.Buffer
	err := Contents(&buf, &service.DisplayConfig{Format: "human-readable"}, parsed)
	require.NoError(t, err)
	out := buf.String()

	require.Contains(t, out, `class="ach-code"`)
	require.Contains(t, out, `title="Insufficient Funds: Available balance is not sufficient to cover the dollar value of the debit entry"`)
	require.Contains(t, out, ">R01</span>")
	require.Contains(t, out, `title="No Account/Unable to Locate Account: Account number structure is valid and passes editing process, but does not correspond to individual or is not an open account"`)
	require.Contains(t, out, ">R03</span>")
	require.Equal(t, 2, strings.Count(out, `class="ach-code"`))
}

func TestContents_CorrectionCodeHover(t *testing.T) {
	parsed := readTestdata(t, "cor-example.ach")

	var buf bytes.Buffer
	err := Contents(&buf, &service.DisplayConfig{Format: "human-readable"}, parsed)
	require.NoError(t, err)
	out := buf.String()

	require.Contains(t, out, `title="Incorrect bank account number: Bank account number incorrect or formatted incorrectly"`)
	require.Contains(t, out, ">C01</span>")
	require.Equal(t, 1, strings.Count(out, `class="ach-code"`))
}

func TestContents_RefusedNOCHover(t *testing.T) {
	parsed := readTestdata(t, "cor-example.ach")
	achFile, ok := parsed.Document.(*filelist.ACHFile)
	require.True(t, ok)

	entry := achFile.File.Batches[0].GetEntries()[0]
	entry.Addenda98 = nil
	refused := ach.NewAddenda98Refused()
	refused.RefusedChangeCode = "C62"
	refused.OriginalTrace = "059999990000003"
	refused.OriginalDFI = "05999999"
	refused.CorrectedData = "68-6547"
	refused.ChangeCode = "C01"
	refused.TraceSequenceNumber = "0000002"
	refused.TraceNumber = "059999990000001"
	entry.Addenda98Refused = refused

	var buf bytes.Buffer
	err := Contents(&buf, &service.DisplayConfig{Format: "human-readable"}, parsed)
	require.NoError(t, err)
	out := buf.String()

	require.Contains(t, out, "Addenda98Refused")
	require.Contains(t, out, `title="Incorrect Trace Number"`)
	require.Contains(t, out, ">C62</span>")
	require.Contains(t, out, ">C01</span>")
	require.Equal(t, 2, strings.Count(out, `class="ach-code"`))
}

func TestContents_UnknownCodeHover(t *testing.T) {
	parsed := readTestdata(t, "return-WEB.ach")
	achFile := parsed.Document.(*filelist.ACHFile)
	achFile.File.Batches[0].GetEntries()[0].Addenda99.ReturnCode = "R00"

	var buf bytes.Buffer
	require.NoError(t, Contents(&buf, &service.DisplayConfig{}, parsed))
	out := buf.String()
	require.Contains(t, out, `title="Unknown ACH code"`)
	require.Contains(t, out, ">R00</span>")
}

func TestRenderDescribedHTML_EscapesAndFormats(t *testing.T) {
	got := string(RenderDescribedHTML("Name <script>\x00R01\x00"))
	require.Contains(t, got, "Name &lt;script&gt;")
	require.NotContains(t, got, "<script>")
	require.Contains(t, got, `<span class="ach-code" title="Insufficient Funds: Available balance is not sufficient to cover the dollar value of the debit entry">R01</span>`)
}

func TestContents_PendingFedACHFormat(t *testing.T) {
	parsed, err := filelist.Read("balance.eod", strings.NewReader("unused"))
	require.NoError(t, err)

	var buf bytes.Buffer
	err = Contents(&buf, &service.DisplayConfig{Format: "human-readable"}, parsed)
	require.NoError(t, err)
	require.Contains(t, buf.String(), "FedACH end-of-day balance report")
	require.Contains(t, buf.String(), "not yet supported")
}

func readTestdata(t *testing.T, parts ...string) *filelist.File {
	t.Helper()

	path := filepath.Join(append([]string{"..", "..", "..", "testdata"}, parts...)...)
	fd, err := os.Open(path)
	require.NoError(t, err)
	t.Cleanup(func() { fd.Close() })

	parsed, err := filelist.Read(filepath.Base(path), fd)
	require.NoError(t, err)
	return parsed
}

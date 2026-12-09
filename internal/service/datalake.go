package service

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// ErrNoLedger reports a ledger outside the source's availability.
var ErrNoLedger = errors.New("ledger not available in source")

// LocalLake reads .xdr.gz ledger files from a local directory
// laid out as <dir>/<seq>.xdr.gz. Used for offline replay and
// tests; the SEP-54 public layout maps onto it via a downloader.
type LocalLake struct {
	Dir string
}

// LedgerMeta implements LedgerSource.
func (l LocalLake) LedgerMeta(ctx context.Context, seq uint32) (string, error) {
	for _, name := range []string{
		fmt.Sprintf("%d.xdr.gz", seq),
		fmt.Sprintf("%09d.xdr.gz", seq),
	} {
		raw, err := os.ReadFile(filepath.Join(l.Dir, name))
		if err == nil {
			out, err := gunzip(raw)
			if err != nil {
				return "", err
			}
			// Lake files hold raw XDR; callers get base64.
			return b64Encode(out), nil
		}
	}
	return "", ErrNoLedger
}

func gunzip(raw []byte) ([]byte, error) {
	r, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(r)
}

// HTTPLake fetches ledger files from a public data-lake bucket
// over plain HTTP(S). Bucket is e.g.
// "https://s3.us-east-1.amazonaws.com/aws-public-blockchain"
// and Path the SEP-54 prefix, e.g.
// "v1.1/stellar/ledgers/pubnet/<bucket-0000-0999>".
//
// SEP-54 stores one gzipped XDR file per ledger inside
// 1000-ledger buckets. This is a best-effort v0: it constructs the
// documented path; bucket listing is M2 work.
type HTTPLake struct {
	Base   string // scheme://host
	Path   string // v1.1/stellar/ledgers/pubnet
	Client *http.Client
}

// LedgerMeta implements LedgerSource.
func (l HTTPLake) LedgerMeta(ctx context.Context, seq uint32) (string, error) {
	bucket := int(seq) / 1000
	key := fmt.Sprintf("%s/%04d-%04d/%09d.xdr.gz", l.Path, bucket*1000, bucket*1000+999, seq)
	url := l.Base + "/" + key
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	cl := l.Client
	if cl == nil {
		cl = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := cl.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return "", ErrNoLedger
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("lake GET %s: HTTP %d", url, resp.StatusCode)
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	out, err := gunzip(raw)
	if err != nil {
		return "", err
	}
	return b64Encode(out), nil
}

func b64Encode(b []byte) string {
	return base64.StdEncoding.EncodeToString(b)
}

// LakeFor builds a LedgerSource from the DATASTORE_* settings:
// kind is DATASTORE_TYPE (S3 or LOCAL), path is DATASTORE_PATH.
// A nil source (no error) means no lake is configured.
func LakeFor(kind, path string) (LedgerSource, error) {
	switch kind {
	case "S3":
		if path == "" {
			return nil, errors.New("DATASTORE_PATH required for S3 lakes")
		}
		return HTTPLake{
			Base: "https://s3.us-east-1.amazonaws.com/aws-public-blockchain",
			Path: path,
		}, nil
	case "LOCAL":
		if path == "" {
			return nil, errors.New("DATASTORE_PATH required for LOCAL lakes")
		}
		return LocalLake{Dir: path}, nil
	}
	return nil, nil
}

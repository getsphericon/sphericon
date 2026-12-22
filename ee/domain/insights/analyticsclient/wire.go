// Package analyticsclient is the app's side of the Analytics store (ADR 0347): the client that fills
// the Condition compiler's Event set port over the store's internal HTTP API, and the wire format
// both sides speak. The store itself is a module of its own (ee/analyticsstore) that imports this
// package for the format; this package links no DuckDB and builds without cgo.
//
// Governed by ee/LICENSE.
package analyticsclient

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"time"
)

// The routes and headers of the store's API. A Workspace's tests are POSTed as JSON, a
// []condition.SetTest, and answered in the binary format of EncodeAnswer.
const (
	// SetsPath is the route that answers a Workspace's tests; the Workspace's id is appended.
	SetsPath = "/v1/workspaces/"
	// SetsSuffix ends the route of a Workspace's tests.
	SetsSuffix = "/sets"
	// AnswerType is the content type of a binary answer.
	AnswerType = "application/vnd.sphericon.idsets"
)

// State is why a store did not answer, as the body of a refusal says.
type State string

// The refusals a store makes with a JSON body {"state": ...}.
const (
	// Loading: the Workspace's history is not loaded yet (409).
	Loading State = "loading"
	// Unsupported: a test is one the store does not answer yet (422).
	Unsupported State = "unsupported"
	// Standby: the process does not hold the writer's lock yet and serves nothing (503).
	Standby State = "standby"
)

// Answer is a store's answer: the sorted Contact ids that pass each test in the order asked, and the
// watermark it answered as of.
type Answer struct {
	Sets [][]int64
	// Horizon is the safe horizon the Workspace was loaded up to, and ReadAt the moment it was read.
	Horizon uint64
	ReadAt  time.Time
}

// EncodeAnswer encodes a as: the horizon (8 bytes), the read moment in Unix nanoseconds (8 bytes), the
// number of sets (uvarint), then each set as its length and the differences of its ascending ids, all
// uvarints.
func EncodeAnswer(a Answer) ([]byte, error) {
	out := make([]byte, 16, 16+len(a.Sets)*binary.MaxVarintLen32)
	binary.BigEndian.PutUint64(out[:8], a.Horizon)
	binary.BigEndian.PutUint64(out[8:], uint64(a.ReadAt.UnixNano()))
	out = binary.AppendUvarint(out, uint64(len(a.Sets)))
	for _, set := range a.Sets {
		out = binary.AppendUvarint(out, uint64(len(set)))
		prev := int64(0)
		for _, id := range set {
			if id <= prev {
				return nil, fmt.Errorf("analyticsclient: a set is not ascending at %d", id)
			}
			out = binary.AppendUvarint(out, uint64(id-prev)) //nolint:gosec // ids ascend, so the difference is positive
			prev = id
		}
	}
	return out, nil
}

// ReadAnswer reads what EncodeAnswer wrote.
func ReadAnswer(r io.Reader) (Answer, error) {
	br := bufio.NewReader(r)
	var head [16]byte
	if _, err := io.ReadFull(br, head[:]); err != nil {
		return Answer{}, fmt.Errorf("analyticsclient: read the watermark: %w", err)
	}
	a := Answer{
		Horizon: binary.BigEndian.Uint64(head[:8]),
		ReadAt:  time.Unix(0, int64(binary.BigEndian.Uint64(head[8:]))).UTC(), //nolint:gosec // the nanoseconds were written from an int64
	}
	n, err := binary.ReadUvarint(br)
	if err != nil {
		return Answer{}, fmt.Errorf("analyticsclient: read the number of sets: %w", err)
	}
	a.Sets = make([][]int64, 0, min(n, 1<<10))
	for range n {
		size, err := binary.ReadUvarint(br)
		if err != nil {
			return Answer{}, fmt.Errorf("analyticsclient: read a set's size: %w", err)
		}
		set := make([]int64, 0, min(size, 1<<20))
		prev := int64(0)
		for range size {
			d, err := binary.ReadUvarint(br)
			if err != nil {
				return Answer{}, errors.Join(errors.New("analyticsclient: read an id"), err)
			}
			prev += int64(d) //nolint:gosec // a difference written from a positive int64
			set = append(set, prev)
		}
		a.Sets = append(a.Sets, set)
	}
	return a, nil
}

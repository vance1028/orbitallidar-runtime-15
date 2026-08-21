package rangingfeed

import (
	"errors"
	"time"
)

var (
	ErrConflict     = errors.New("rangingfeed conflict")
	ErrInvalid      = errors.New("rangingfeed invalid")
	ErrUnavailable  = errors.New("rangingfeed unavailable")
	ErrUnauthorized = errors.New("rangingfeed unauthorized")
)

type Scope struct {
	TenantID      string
	MissionID     string
	StationID     string
	ObservationID string
}

type Tile struct {
	Index   int
	Digest  string
	Payload []byte
}

type Stream struct {
	Key           string
	Scope         Scope
	ExpectedTiles int
	Tiles         map[int]Tile
	Labels        map[string]string
	State         string
	Version       int64
}

type Record struct {
	StreamKey string
	Checksum  string
	Payload   []byte
	SealedAt  time.Time
}

type DecodeError struct {
	Codec string
	Cause error
}

func (e *DecodeError) Error() string { return "decode " + e.Codec + ": " + e.Cause.Error() }
func (e *DecodeError) Unwrap() error { return e.Cause }

type Decoder interface {
	Decode([]byte) ([]byte, error)
}

type DecoderFunc func([]byte) ([]byte, error)

func (f DecoderFunc) Decode(input []byte) ([]byte, error) { return f(input) }

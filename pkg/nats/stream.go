package nats

import (
	"fmt"

	natsgo "github.com/nats-io/nats.go"

	"simora/pkg/richerror"
)

type Stream struct {
	js natsgo.JetStreamContext
}

func NewStream(js natsgo.JetStreamContext) *Stream {
	return &Stream{
		js: js,
	}
}

func (s *Stream) Ensure() error {
	const op = "pkg.nats.Stream.Ensure"

	if s == nil || s.js == nil {
		return richerror.New(op).
			WithKind(richerror.KindUnexpected).
			WithMessage(errJetStreamNilStream)
	}

	config := &natsgo.StreamConfig{
		Name: StreamName,
		Subjects: []string{
			"tenant.*",
			"business.*",
			"product.*",
		},
		Storage:   natsgo.FileStorage,
		Retention: natsgo.LimitsPolicy,
	}

	_, err := s.js.AddStream(config)
	if err != nil {
		// Stream already exists.
		if err == natsgo.ErrStreamNameAlreadyInUse {
			return nil
		}

		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(errCreateStream)
	}

	return nil
}

func (s *Stream) Info() (*natsgo.StreamInfo, error) {
	const op = "pkg.nats.Stream.Info"

	if s == nil || s.js == nil {
		return nil, richerror.New(op).
			WithKind(richerror.KindUnexpected).
			WithMessage(errJetStreamNilStream)
	}

	info, err := s.js.StreamInfo(StreamName)
	if err != nil {
		return nil, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(fmt.Sprintf("failed to get stream info: %s", StreamName))
	}

	return info, nil
}

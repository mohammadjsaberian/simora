package nats

const (
	errJetStreamNilConsumer    = "jetstream is nil"
	errSubjectRequiredConsumer = "subject is required"
	errDurableNameRequired     = "durable name is required"
	errHandlerRequired         = "handler is required"
	errSubscribe               = "failed to subscribe"
)

const (
	msgNATSPublished = "message published"

	errJetStreamNil    = "jetstream is nil"
	errSubjectRequired = "subject is required"
	errPublishMessage  = "failed to publish message"
)

const (
	StreamName = "SIMORA_EVENTS"

	errJetStreamNilStream = "jetstream is nil"
	errCreateStream       = "failed to create stream"
)

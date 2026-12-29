package audio

// Capture opens the default microphone for one utterance.
type Capture interface {
	Start() (Stream, error)
}

// Stream yields 16 kHz mono signed 16-bit chunks. Stop asks capture to finish
// and close Chunks after the final samples have been delivered.
type Stream interface {
	Chunks() <-chan []int16
	Stop()
	Err() error
}

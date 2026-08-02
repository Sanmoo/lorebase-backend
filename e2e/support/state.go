package support

type TestState struct {
	LastResponse        *APIResponse
	LastRequestMethod   string
	LastRequestPath     string
	LastRequestHeaders  map[string]string
	Data                map[string]string
	CleanupKeys         []CleanupKey
	S3CleanupObjects    []S3CleanupObject
	LastTrackedSeriesID string
	Headers             map[string]string
}

type CleanupKey struct {
	Table string
	PK    string
	SK    string
}

type S3CleanupObject struct {
	Bucket string
	Key    string
}

func NewTestState() *TestState {
	return &TestState{
		Data:             make(map[string]string),
		CleanupKeys:      make([]CleanupKey, 0),
		S3CleanupObjects: make([]S3CleanupObject, 0),
		Headers:          make(map[string]string),
	}
}

func (s *TestState) Set(key, value string) {
	s.Data[key] = value
}

func (s *TestState) Get(key string) string {
	return s.Data[key]
}

func (s *TestState) TrackCleanup(table, pk, sk string) {
	s.CleanupKeys = append(s.CleanupKeys, CleanupKey{Table: table, PK: pk, SK: sk})
}

func (s *TestState) TrackS3Cleanup(bucket, key string) {
	s.S3CleanupObjects = append(s.S3CleanupObjects, S3CleanupObject{Bucket: bucket, Key: key})
}

func (s *TestState) Reset() {
	s.LastResponse = nil
	s.LastRequestMethod = ""
	s.LastRequestPath = ""
	s.LastRequestHeaders = nil
	s.Data = make(map[string]string)
	s.CleanupKeys = make([]CleanupKey, 0)
	s.S3CleanupObjects = make([]S3CleanupObject, 0)
	s.LastTrackedSeriesID = ""
	s.Headers = make(map[string]string)
}

// RecordRequest stores the last HTTP request so read assertions can replay it
// when eventually-consistent reads need a bounded retry.
func (s *TestState) RecordRequest(method, path string, headers map[string]string) {
	s.LastRequestMethod = method
	s.LastRequestPath = path
	cloned := make(map[string]string, len(headers))
	for k, v := range headers {
		cloned[k] = v
	}
	s.LastRequestHeaders = cloned
}

func (s *TestState) SetHeader(key, value string) {
	if s.Headers == nil {
		s.Headers = make(map[string]string)
	}
	s.Headers[key] = value
}

func (s *TestState) GetHeaders() map[string]string {
	if s.Headers == nil {
		return map[string]string{}
	}
	return s.Headers
}

package support

type TestState struct {
	LastResponse       *APIResponse
	Data               map[string]string
	CleanupKeys        []CleanupKey
	LastTrackedSeriesID string
}

type CleanupKey struct {
	Table string
	PK    string
	SK    string
}

func NewTestState() *TestState {
	return &TestState{
		Data:        make(map[string]string),
		CleanupKeys: make([]CleanupKey, 0),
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

func (s *TestState) Reset() {
	s.LastResponse = nil
	s.Data = make(map[string]string)
	s.CleanupKeys = make([]CleanupKey, 0)
	s.LastTrackedSeriesID = ""
}

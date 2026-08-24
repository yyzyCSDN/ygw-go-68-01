package scan

type Session struct {
	id     int
	reader string
	open   bool
}

func (s *Session) ID() int {
	return s.id
}

func (s *Session) Open() bool {
	return s.open
}

type SessionManager struct {
	nextID   int
	open     int
	sessions map[int]*Session
}

func NewSessionManager() *SessionManager {
	return &SessionManager{sessions: make(map[int]*Session)}
}

func (m *SessionManager) Open(reader string) *Session {
	m.nextID++
	session := &Session{id: m.nextID, reader: reader, open: true}
	m.sessions[session.id] = session
	m.open++
	return session
}

func (m *SessionManager) CloseSession(session *Session) {
	if session == nil || !session.open {
		return
	}
	session.open = false
	if _, ok := m.sessions[session.id]; ok {
		delete(m.sessions, session.id)
		m.open--
	}
}

func (m *SessionManager) OpenCount() int {
	return m.open
}

func (m *SessionManager) Count() int {
	return len(m.sessions)
}

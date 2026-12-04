package channel

import (
	"bufio"
	"net"
	"time"

	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
)

// sendTimeout bounds every dial and write. The Relay sends from its own
// goroutine, never from the pumps, so even this delay never reaches GnuPG.
const sendTimeout = 100 * time.Millisecond

// maxLine caps what the Notifier will read as one message.
const maxLine = 64

// CurrentUserSID returns the SID of the user running this process.
func CurrentUserSID() (string, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", err
	}
	return user.User.Sid.String(), nil
}

// Sender is the Relay's end. Send never blocks for longer than sendTimeout
// and never reports failure: a missing, hung or crashed Notifier just means
// "nobody listening".
type Sender struct {
	name string
	conn net.Conn
}

// NewSender returns a Sender for the named pipe. It connects lazily.
func NewSender(pipeName string) *Sender { return &Sender{name: pipeName} }

// Send delivers m if the Notifier is there to take it, and drops it if not.
func (s *Sender) Send(m Message) {
	for attempt := 0; attempt < 2; attempt++ { // a stale connection gets one redial
		if s.conn == nil {
			timeout := sendTimeout
			c, err := winio.DialPipe(s.name, &timeout)
			if err != nil {
				return
			}
			s.conn = c
		}
		s.conn.SetWriteDeadline(time.Now().Add(sendTimeout))
		if _, err := s.conn.Write(Encode(m)); err == nil {
			return
		}
		s.conn.Close()
		s.conn = nil
	}
}

// Close drops the connection.
func (s *Sender) Close() {
	if s.conn != nil {
		s.conn.Close()
		s.conn = nil
	}
}

// Listen creates the Notifier's end of the pipe, which only the user with
// the given SID can open. It fails if another Notifier already holds it.
func Listen(pipeName, sid string) (net.Listener, error) {
	return winio.ListenPipe(pipeName, &winio.PipeConfig{
		SecurityDescriptor: "D:P(A;;GA;;;" + sid + ")",
		InputBufferSize:    4096,
		OutputBufferSize:   4096,
	})
}

// Serve accepts Relays on l and calls handle for each valid message, until l
// is closed. Lines that are too long or not a valid message close that
// connection.
func Serve(l net.Listener, handle func(Message)) error {
	for {
		c, err := l.Accept()
		if err != nil {
			return err
		}
		go func() {
			defer c.Close()
			sc := bufio.NewScanner(c)
			sc.Buffer(make([]byte, maxLine), maxLine)
			for sc.Scan() {
				m, ok := Decode(sc.Text())
				if !ok {
					return
				}
				handle(m)
			}
		}()
	}
}

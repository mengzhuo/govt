package pty

import "testing"

type fakeTransport struct{}

func (fakeTransport) Read([]byte) (int, error)    { return 0, nil }
func (fakeTransport) Write(p []byte) (int, error) { return len(p), nil }
func (fakeTransport) Close() error                { return nil }
func (fakeTransport) Resize(int, int) error       { return nil }
func (fakeTransport) Wait() (int, error)          { return 0, nil }

func TestTransportContract(t *testing.T) {
	var tr Transport = fakeTransport{}
	if err := tr.Resize(80, 24); err != nil {
		t.Fatal(err)
	}
	if n, err := tr.Write([]byte("x")); n != 1 || err != nil {
		t.Fatalf("write = %d %v", n, err)
	}
	if code, err := tr.Wait(); code != 0 || err != nil {
		t.Fatalf("wait = %d %v", code, err)
	}
}

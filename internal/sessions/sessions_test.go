package sessions

import (
	"testing"
)

func TestRefreshNoDuplicatePaths(t *testing.T) {
	sm := NewSessionManager()
	// Refresh with no duplicates should work fine.
	sm.refresh([]string{"file1.txt", "file2.txt", "file3.txt"})
	// Publish should not panic with nil channels.
	sm.publish(map[string][]byte{
		"file1.txt": []byte("result1"),
		"file2.txt": []byte("result2"),
	})
	// After publish, parsing map should be cleaned up.
}

func TestPublishSkipsNilChannel(t *testing.T) {
	sm := NewSessionManager()
	// Set up a parsing entry with nil channel (simulating the bug scenario).
	sm.parsing["test.txt"] = &parsedFile{path: "test.txt"} // ch is nil zero value
	// Publish should skip nil channel without panicking.
	sm.publish(map[string][]byte{
		"test.txt": []byte("result"),
	})
	// After publish, entry should be cleaned up.
	// Verify the entry was removed.
	if _, ok := sm.parsing["test.txt"]; ok {
		t.Fatal("expected entry to be removed after publish")
	}
}

func TestStatsInNoPanic(t *testing.T) {
	sm := NewSessionManager()
	// Add an entry with a channel - but don't call publish first so the entry persists.
	sm.parsing["test.txt"] = &parsedFile{path: "test.txt", ch: make(chan []byte, 1)}
	// Send result directly to channel (simulating what publish would do).
	select {
	case sm.parsing["test.txt"].ch <- []byte("result"):
	default:
	}
	// StatsAndNative should not panic.
	count, err := sm.StatsAndNative()
	if err != nil {
		t.Fatalf("StatsAndNative returned error: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected count 1, got %d", count)
	}
}

func TestVerifySessionID(t *testing.T) {
	sm := NewSessionManager()
	// Unknown path should return false.
	if sm.VerifySessionID("nonexistent.txt") {
		t.Fatal("expected false for nonexistent path")
	}
	// Known path with nil channel should return false.
	sm.parsing["test.txt"] = &parsedFile{path: "test.txt"} // ch is nil
	if sm.VerifySessionID("test.txt") {
		t.Fatal("expected false for path with nil channel")
	}
	// Known path with non-nil channel should return true.
	sm.parsing["test.txt"] = &parsedFile{path: "test.txt", ch: make(chan []byte, 1)}
	if !sm.VerifySessionID("test.txt") {
		t.Fatal("expected true for path with non-nil channel")
	}
}

func TestRefreshDuplicatePathsInWant(t *testing.T) {
	sm := NewSessionManager()
	// Refresh with duplicate paths in want should not panic and should only create one entry.
	sm.refresh([]string{"file1.txt", "file1.txt", "file2.txt"})
	// After refresh, there should be entries for file1.txt and file2.txt, but file1.txt should have only one channel.
	if _, ok := sm.parsing["file1.txt"]; !ok {
		t.Fatal("expected file1.txt entry to exist")
	}
	if _, ok := sm.parsing["file2.txt"]; !ok {
		t.Fatal("expected file2.txt entry to exist")
	}
	// Publish should not panic with duplicate paths.
	sm.publish(map[string][]byte{
		"file1.txt": []byte("result1"),
		"file2.txt": []byte("result2"),
	})
	// After publish, parsing map should be cleaned up.
	if _, ok := sm.parsing["file1.txt"]; ok {
		t.Fatal("expected file1.txt entry to be removed after publish")
	}
	if _, ok := sm.parsing["file2.txt"]; ok {
		t.Fatal("expected file2.txt entry to be removed after publish")
	}
}

func TestPublishDuplicatePaths(t *testing.T) {
	sm := NewSessionManager()
	// Set up parsing entries manually to simulate duplicate path scenario.
	sm.parsing["test.txt"] = &parsedFile{path: "test.txt", ch: make(chan []byte, 1)}
	// Publish with the same path should not panic.
	sm.publish(map[string][]byte{
		"test.txt": []byte("result"),
	})
	// Entry should be cleaned up.
	if _, ok := sm.parsing["test.txt"]; ok {
		t.Fatal("expected entry to be removed after publish")
	}
}

func TestPublishWithMixedPaths(t *testing.T) {
	sm := NewSessionManager()

	// Set up parsing entries: some with channels, one with nil channel.
	sm.parsing["valid.txt"] = &parsedFile{path: "valid.txt", ch: make(chan []byte, 1)}
	sm.parsing["nilchan.txt"] = &parsedFile{path: "nilchan.txt"} // ch is nil
	// "unknown.txt" is not in the parsing map.

	// Publish results for all scenarios.
	sm.publish(map[string][]byte{
		"valid.txt":      []byte("valid result"),
		"nilchan.txt":    []byte("nil channel result"),
		"unknown.txt":    []byte("unknown result"),
		"another_valid":  []byte("another valid result"),
	})

	// "valid.txt" entry should be removed after publish.
	if _, ok := sm.parsing["valid.txt"]; ok {
		t.Error("expected valid.txt entry to be removed after publish")
	}

	// "nilchan.txt" entry should be removed after publish (nil channel guard).
	if _, ok := sm.parsing["nilchan.txt"]; ok {
		t.Error("expected nilchan.txt entry to be removed after publish")
	}

	// "unknown.txt" was never in the map, so it should still be absent.
	// (No entry to check; just verify no panic occurred.)

	// "another_valid" was not in the parsing map, so it should have been skipped.
	// Verify the remaining entries.
	if _, ok := sm.parsing["nilchan.txt"]; ok {
		t.Error("unexpected entry still present")
	}
}

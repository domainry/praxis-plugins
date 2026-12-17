package governance

import (
	"strconv"
	"testing"
)

func TestConcurrentPolicyInitializationAndUpdates(t *testing.T) {
	store, err := NewStore(testDSN(t), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	const writers = 16
	start := make(chan struct{})
	results := make(chan error, writers)
	for i := range writers {
		go func() {
			<-start
			_, err := store.UpdatePolicy("tenant", "actor", "service", strconv.Itoa(i), TenantPolicy{StrictAllowlist: true})
			results <- err
		}()
	}
	close(start)
	for range writers {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	var rev int
	if err := store.db.QueryRow("SELECT revision FROM plugin_tenant_policies WHERE tenant_id = $1", "tenant").Scan(&rev); err != nil {
		t.Fatal(err)
	}
	if rev != writers+1 {
		t.Fatalf("revision = %d, want %d", rev, writers+1)
	}
}

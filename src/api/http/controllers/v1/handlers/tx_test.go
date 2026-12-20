package handlers

import (
	"errors"
	"testing"
)

func TestFinishTxRollsBackAndRepanics(t *testing.T) {
	rollbackCalled := false
	commitCalled := false
	work := func() error { panic("boom") }
	commit := func() error {
		commitCalled = true
		return nil
	}
	rollback := func() { rollbackCalled = true }

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic to propagate")
		}
		if !rollbackCalled {
			t.Fatal("expected rollback on panic")
		}
		if commitCalled {
			t.Fatal("did not expect commit on panic")
		}
	}()

	_ = finishTx(work, commit, rollback)
}

func TestFinishTxRollsBackOnWorkError(t *testing.T) {
	want := errors.New("work failed")
	rollbackCalled := false
	commitCalled := false
	err := finishTx(
		func() error { return want },
		func() error {
			commitCalled = true
			return nil
		},
		func() { rollbackCalled = true },
	)

	if !errors.Is(err, want) {
		t.Fatalf("finishTx() error = %v, want %v", err, want)
	}
	if !rollbackCalled {
		t.Fatal("expected rollback on work error")
	}
	if commitCalled {
		t.Fatal("did not expect commit on work error")
	}
}

func TestFinishTxRollsBackOnCommitError(t *testing.T) {
	want := errors.New("commit failed")
	rollbackCalled := false
	err := finishTx(
		func() error { return nil },
		func() error { return want },
		func() { rollbackCalled = true },
	)

	if !errors.Is(err, want) {
		t.Fatalf("finishTx() error = %v, want %v", err, want)
	}
	if !rollbackCalled {
		t.Fatal("expected rollback on commit error")
	}
}

func TestFinishTxCommitsAndDoesNotRollBackOnSuccess(t *testing.T) {
	rollbackCalled := false
	commitCalled := false
	err := finishTx(
		func() error { return nil },
		func() error {
			commitCalled = true
			return nil
		},
		func() { rollbackCalled = true },
	)

	if err != nil {
		t.Fatalf("finishTx() error = %v, want nil", err)
	}
	if !commitCalled {
		t.Fatal("expected commit on success")
	}
	if rollbackCalled {
		t.Fatal("did not expect rollback on success")
	}
}

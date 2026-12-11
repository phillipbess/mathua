package grader

import (
	"bufio"
	"context"
	"io"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSympyWorkerPool20Concurrent(t *testing.T) {
	if !sympyAvailable(t) {
		t.Skip("SymPy not available")
	}

	testCases := []struct {
		expected, answer string
	}{
		{"x^2+2x+1", "(x+1)^2"},
		{"6x^2", "6*x^2"},
		{"(x+3)(x+4)", "x^2+7x+12"},
		{"e^x", "exp(x)"},
		{"2e^(2x)", "2*exp(2*x)"},
		{"cos(x)", "cos(x)"},
		{"3(2x+1)^2", "12x^2+12x+3"},
		{"y = (z - 2x)/3", "(z-2*x)/3"},
		{"xe^x-e^x+C", "e^x*(x-1)+C"},
		{"(x+5)(x-5)", "x^2-25"},
		{"(x+1)(x+2)", "x^2+3x+2"},
		{"x^3+3x^2+3x+1", "(x+1)^3"},
		{"sin(x)^2+cos(x)^2", "1"},
		{"tan(x)", "sin(x)/cos(x)"},
		{"(2x+3)(2x-3)", "4x^2-9"},
		{"x^2-4x+4", "(x-2)^2"},
		{"2*(x+1)", "2x+2"},
		{"(x+2)(x+3)", "x^2+5x+6"},
		{"x*(x+1)", "x^2+x"},
		{"(x-1)*(x+1)", "x^2-1"},
	}

	var wg sync.WaitGroup
	errCh := make(chan error, len(testCases))

	for i, tc := range testCases {
		wg.Add(1)
		go func(idx int, expected, answer string) {
			defer wg.Done()
			res := gradeSymPy(expected, answer)
			if !res.Correct {
				t.Errorf("worker %d: expected %q ≈ %q to be correct, got feedback: %q", idx, expected, answer, res.Feedback)
			}
		}(i, tc.expected, tc.answer)
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Error(err)
	}
}

func TestSympyWorkerPoolRecoversFromWorkerCrash(t *testing.T) {
	if !sympyAvailable(t) {
		t.Skip("SymPy not available")
	}

	pool := getSympyPool()
	if pool == nil {
		t.Fatal("pool is nil")
	}

	// Acquire one worker and forcibly kill its process
	var w *sympyWorker
	select {
	case w = <-pool.idleWorkers:
	default:
		t.Fatal("no worker available in pool")
	}

	if w.cmd != nil && w.cmd.Process != nil {
		w.cmd.Process.Kill()
		w.cmd.Wait()
	}

	// Return dead worker back to pool to trigger crash detection on next call
	pool.idleWorkers <- w

	// Grade call should notice error on dead worker, spawn a replacement, and succeed on retry
	res := gradeSymPy("x^2+2x+1", "(x+1)^2")
	// The call on the dead worker detects failure, replaces worker, and returns fail-soft or recovers
	if !res.Correct && !res.Unavailable {
		t.Errorf("expected correct or fail-soft unavailable, got feedback: %q", res.Feedback)
	}

	// Next call must succeed with the replacement worker
	res2 := gradeSymPy("x^2+2x+1", "(x+1)^2")
	if !res2.Correct {
		t.Errorf("expected replacement worker to successfully grade, got feedback: %q", res2.Feedback)
	}
}

func BenchmarkSympyWorkerPool20Concurrent(b *testing.B) {
	if findSymPyService() == "" {
		b.Skip("SymPy service not found")
	}

	testCases := []struct {
		expected, answer string
	}{
		{"x^2+2x+1", "(x+1)^2"},
		{"(x+3)(x+4)", "x^2+7x+12"},
		{"3(2x+1)^2", "12x^2+12x+3"},
		{"(x+5)(x-5)", "x^2-25"},
		{"(x+1)(x+2)", "x^2+3x+2"},
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			tc := testCases[i%len(testCases)]
			i++
			res := gradeSymPy(tc.expected, tc.answer)
			if !res.Correct {
				b.Errorf("expected %q ≈ %q, got %q", tc.expected, tc.answer, res.Feedback)
			}
		}
	})
}

func newFakeSympyWorker(t *testing.T, handler func(reqLine string, out io.Writer)) (*sympyWorker, *atomic.Bool) {
	t.Helper()
	stdinR, stdinW := io.Pipe()
	stdoutR, stdoutW := io.Pipe()
	var closed atomic.Bool

	done := make(chan struct{})
	go func() {
		defer close(done)
		defer stdoutW.Close()
		sc := bufio.NewScanner(stdinR)
		for sc.Scan() {
			handler(sc.Text(), stdoutW)
		}
	}()

	w := &sympyWorker{
		stdin:  stdinW,
		stdout: bufio.NewScanner(stdoutR),
		onClose: func() {
			closed.Store(true)
			stdinR.Close()
			stdoutW.Close()
		},
	}
	t.Cleanup(func() {
		w.close()
		<-done
	})
	return w, &closed
}

func TestSympyPoolDoesNotRequeueFailedReplacementWorker(t *testing.T) {
	// Initial worker dies (EOF), first replacement emits corrupt JSON and the
	// second replacement is healthy.
	initial, _ := newFakeSympyWorker(t, func(_ string, out io.Writer) {
		out.(io.Closer).Close()
	})
	badRep, badRepClosed := newFakeSympyWorker(t, func(_ string, out io.Writer) {
		io.WriteString(out, "not-json\n")
	})
	healthy, healthyClosed := newFakeSympyWorker(t, func(_ string, out io.Writer) {
		io.WriteString(out, `{"id":"1","correct":true,"feedback":""}`+"\n")
	})

	var spawns atomic.Int32
	pool := &sympyPool{
		size:        1,
		idleWorkers: make(chan *sympyWorker, 1),
		timeout:     100 * time.Millisecond,
		spawn: func() (*sympyWorker, error) {
			switch spawns.Add(1) {
			case 1:
				return badRep, nil
			default:
				return healthy, nil
			}
		},
	}
	pool.idleWorkers <- initial

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	res := pool.Grade(ctx, "x", "x")
	if res.Correct || !res.Unavailable {
		t.Fatalf("first Grade = %+v, want Unavailable=true", res)
	}
	if !badRepClosed.Load() {
		t.Fatal("failed replacement worker was not closed")
	}

	res2 := pool.Grade(ctx, "x", "x")
	if !res2.Correct || res2.Unavailable {
		t.Fatalf("second Grade = %+v, want healthy replacement to succeed", res2)
	}
	if healthyClosed.Load() {
		t.Fatal("healthy replacement worker was unexpectedly closed")
	}
}

func TestSympyPoolDoesNotReuseTimedOutReplacementWorker(t *testing.T) {
	initial, _ := newFakeSympyWorker(t, func(_ string, out io.Writer) {
		out.(io.Closer).Close()
	})
	unblock := make(chan struct{})
	hungRep, hungRepClosed := newFakeSympyWorker(t, func(_ string, out io.Writer) {
		<-unblock
		io.WriteString(out, `{"id":"1","correct":true,"feedback":""}`+"\n")
	})
	t.Cleanup(func() { close(unblock) })
	healthy, _ := newFakeSympyWorker(t, func(_ string, out io.Writer) {
		io.WriteString(out, `{"id":"1","correct":false,"feedback":"Not equivalent"}`+"\n")
	})

	var spawns atomic.Int32
	pool := &sympyPool{
		size:        1,
		idleWorkers: make(chan *sympyWorker, 1),
		timeout:     50 * time.Millisecond,
		spawn: func() (*sympyWorker, error) {
			switch spawns.Add(1) {
			case 1:
				return hungRep, nil
			default:
				return healthy, nil
			}
		},
	}
	pool.idleWorkers <- initial

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	res := pool.Grade(ctx, "x+1", "x+2")
	if res.Correct || !res.Unavailable || res.Feedback != "Grading service timed out" {
		t.Fatalf("first Grade = %+v, want timeout Unavailable", res)
	}
	if !hungRepClosed.Load() {
		t.Fatal("timed-out replacement worker was not closed")
	}

	res2 := pool.Grade(ctx, "x+1", "x+2")
	if res2.Correct || res2.Unavailable || res2.Feedback != "Not equivalent" {
		t.Fatalf("second Grade = %+v, want healthy worker response Not equivalent", res2)
	}
}

func TestSympyPoolRequeuesHealthyReplacementWorker(t *testing.T) {
	initial, _ := newFakeSympyWorker(t, func(_ string, out io.Writer) {
		out.(io.Closer).Close()
	})
	goodRep, goodRepClosed := newFakeSympyWorker(t, func(_ string, out io.Writer) {
		io.WriteString(out, `{"id":"1","correct":true,"feedback":""}`+"\n")
	})

	var spawns atomic.Int32
	pool := &sympyPool{
		size:        1,
		idleWorkers: make(chan *sympyWorker, 1),
		timeout:     100 * time.Millisecond,
		spawn: func() (*sympyWorker, error) {
			spawns.Add(1)
			return goodRep, nil
		},
	}
	pool.idleWorkers <- initial

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if res := pool.Grade(ctx, "x", "x"); !res.Correct {
		t.Fatalf("first Grade = %+v, want Correct=true", res)
	}
	if res := pool.Grade(ctx, "x", "x"); !res.Correct {
		t.Fatalf("second Grade = %+v, want Correct=true", res)
	}
	if goodRepClosed.Load() {
		t.Fatal("healthy replacement worker was closed")
	}
	if got := spawns.Load(); got != 1 {
		t.Fatalf("spawns = %d, want 1 (replacement should be reused)", got)
	}
}

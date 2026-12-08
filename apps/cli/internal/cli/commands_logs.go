package cli

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// cmdLogs downloads the router's log bundle and optionally searches its syslog. The router keeps recent syslog in RAM and only periodically writes it to flash, so a power cycle loses the last hours: pull logs before power cycling when diagnosing an outage.
func (a *App) cmdLogs(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("logs", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	out := fs.String("out", "", "save the .tar.gz bundle to this path (default: miwifi-logs-<time>.tar.gz in the current directory)")
	grep := fs.String("grep", "", "print syslog lines matching this regular expression instead of saving the bundle")
	since := fs.Duration("since", 0, "with --grep, only lines from this long ago until now (for example 2h)")
	limit := fs.Int("limit", 200, "with --grep, the most matching lines to print (newest kept)")
	a.bindCommonFlags(fs)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if *grep == "" && (*since != 0) {
		return usageError("--since needs --grep")
	}
	var re *regexp.Regexp
	if *grep != "" {
		var err error
		if re, err = regexp.Compile(*grep); err != nil {
			return usageError(fmt.Sprintf("invalid --grep pattern: %v", err))
		}
	}

	bundle, err := a.newClient().DownloadSystemLog(ctx)
	if err != nil {
		return err
	}
	if re == nil {
		p := *out
		if p == "" {
			p = fmt.Sprintf("miwifi-logs-%s.tar.gz", time.Now().Format("20060102-150405"))
		}
		// 0600: the bundle contains Wi-Fi keys and other credentials.
		if err := os.WriteFile(p, bundle, 0o600); err != nil {
			return err
		}
		abs, _ := filepath.Abs(p)
		if a.JSON {
			return a.writeJSON(map[string]any{"ok": true, "path": abs, "bytes": len(bundle)})
		}
		fmt.Fprintf(a.Out, "Saved %d bytes to %s (contains credentials; do not share it).\n", len(bundle), abs)
		return nil
	}

	var cutoff string
	if *since > 0 {
		cutoff = time.Now().Add(-*since).Format("2006-01-02T15:04:05")
	}
	lines, withheld, err := grepSyslog(bundle, re, cutoff)
	if err != nil {
		return err
	}
	truncated := false
	if *limit > 0 && len(lines) > *limit {
		lines = lines[len(lines)-*limit:]
		truncated = true
	}
	if a.JSON {
		if lines == nil {
			lines = []string{}
		}
		return a.writeJSON(map[string]any{"lines": lines, "truncated": truncated, "withheld": withheld})
	}
	for _, l := range lines {
		fmt.Fprintln(a.Out, l)
	}
	if truncated {
		fmt.Fprintf(a.Err, "(showing the newest %d matches; raise --limit for more)\n", *limit)
	}
	if withheld > 0 {
		fmt.Fprintf(a.Err, "(%d matching lines withheld because they may contain credentials)\n", withheld)
	}
	return nil
}

// grepSyslog searches the syslog files (messages, messages.N, messages.N.gz) in a log bundle and returns matching lines in time order. Lines at or after cutoff (an ISO timestamp prefix, empty for all) are kept; lines that look like they carry credentials are dropped and counted. Configuration files in the bundle are never read.
func grepSyslog(bundle []byte, re *regexp.Regexp, cutoff string) (lines []string, withheld int, err error) {
	gz, err := gzip.NewReader(bytes.NewReader(bundle))
	if err != nil {
		return nil, 0, fmt.Errorf("read log bundle: %w", err)
	}
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, 0, fmt.Errorf("read log bundle: %w", err)
		}
		if hdr.Typeflag != tar.TypeReg || !isSyslogFile(hdr.Name) {
			continue
		}
		var r io.Reader = tr
		if strings.HasSuffix(hdr.Name, ".gz") {
			zr, err := gzip.NewReader(tr)
			if err != nil {
				continue
			}
			r = zr
		}
		sc := bufio.NewScanner(r)
		sc.Buffer(make([]byte, 64<<10), 1<<20)
		for sc.Scan() {
			l := sc.Text()
			if cutoff != "" && (len(l) < len(cutoff) || l[:len(cutoff)] < cutoff) {
				continue
			}
			if !re.MatchString(l) {
				continue
			}
			if hasSecret(l) {
				withheld++
				continue
			}
			lines = append(lines, l)
		}
	}
	// Rotated files overlap in time order only by file; syslog lines start with an ISO timestamp, so a stable sort restores time order.
	sort.SliceStable(lines, func(i, j int) bool { return tsPrefix(lines[i]) < tsPrefix(lines[j]) })
	return lines, withheld, nil
}

var syslogName = regexp.MustCompile(`^messages(\.\d+)?(\.gz)?$`)

func isSyslogFile(name string) bool { return syslogName.MatchString(path.Base(name)) }

func tsPrefix(l string) string {
	if len(l) >= 19 {
		return l[:19]
	}
	return l
}

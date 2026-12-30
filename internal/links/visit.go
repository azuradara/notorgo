package links

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"sync"
	"syscall"
	"time"

	"github.com/hashicorp/golang-lru/v2/expirable"
	"golang.org/x/sync/errgroup"
)

const (
	maxAddresses = 300
	userAgent    = "Mozilla/5.0 (compatible; notorgo; link check)"
)

var (
	ErrPrivate = errors.New("private address")

	Transport = &http.Transport{
		DialContext:         (&net.Dialer{Timeout: 5 * time.Second, Control: refusePrivate}).DialContext,
		TLSHandshakeTimeout: 5 * time.Second,
		DisableKeepAlives:   true,
	}

	client       = &http.Client{Timeout: 10 * time.Second, Transport: Transport}
	visited      = expirable.NewLRU[string, Result](1000, nil, 10*time.Minute)
	youtubeVideo = regexp.MustCompile(`^https?://(www\.|m\.)?(youtube\.com/(watch\?|shorts/)|youtu\.be/)`)

	reservedRanges = []netip.Prefix{
		netip.MustParsePrefix("0.0.0.0/8"),
		netip.MustParsePrefix("100.64.0.0/10"),
		netip.MustParsePrefix("192.0.0.0/24"),
		netip.MustParsePrefix("198.18.0.0/15"),
		netip.MustParsePrefix("240.0.0.0/4"),
		netip.MustParsePrefix("64:ff9b::/96"),
		netip.MustParsePrefix("64:ff9b:1::/48"),
		netip.MustParsePrefix("2002::/16"),
	}
)

type Result struct {
	Status  int
	Missing bool
	Private bool
	Failed  bool
	Size    int64
}

func Visit(ctx context.Context, addresses []string) map[string]Result {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	results := map[string]Result{}
	var lock sync.Mutex
	var group errgroup.Group
	group.SetLimit(20)
	for _, address := range addresses[:min(len(addresses), maxAddresses)] {
		group.Go(func() error {
			result := visit(ctx, address)
			lock.Lock()
			defer lock.Unlock()
			results[address] = result
			return nil
		})
	}

	_ = group.Wait()
	return results
}

func visit(ctx context.Context, address string) Result {
	if result, ok := visited.Get(address); ok {
		return result
	}

	target := address
	isVideo := youtubeVideo.MatchString(address)
	if isVideo {
		target = "https://www.youtube.com/oembed?format=json&url=" + url.QueryEscape(address)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return Result{}
	}

	req.Header.Set("User-Agent", userAgent)
	res, err := client.Do(req)
	if err != nil {
		return failure(ctx, err)
	}

	defer func() { _ = res.Body.Close() }()

	result := Result{Status: res.StatusCode, Size: res.ContentLength}
	if result.Status < http.StatusBadRequest {
		visited.Add(address, result)
		return result
	}

	if isVideo && result.Status < http.StatusInternalServerError && result.Status != http.StatusTooManyRequests {
		result.Status = http.StatusNotFound
	}

	return result
}

func failure(ctx context.Context, err error) Result {
	if errors.Is(err, ErrPrivate) {
		return Result{Private: true}
	}

	if dnsErr, ok := errors.AsType[*net.DNSError](err); ok && dnsErr.IsNotFound {
		return Result{Missing: true}
	}

	return Result{Failed: ctx.Err() == nil}
}

func refusePrivate(_, address string, _ syscall.RawConn) error {
	a, err := netip.ParseAddrPort(address)
	if err != nil {
		return err
	}

	if !IsPublic(a.Addr()) {
		return ErrPrivate
	}

	return nil
}

func IsPublic(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}

	return !slices.ContainsFunc(reservedRanges, func(r netip.Prefix) bool { return r.Contains(ip) })
}

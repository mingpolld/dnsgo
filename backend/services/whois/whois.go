package whois

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/idna"
)

type WhoisResult struct {
	DomainName     string     `json:"domain_name"`
	RootDomain     string     `json:"root_domain,omitempty"`
	ExpirationDate *time.Time `json:"expiration_date"`
	CreationDate   *time.Time `json:"creation_date"`
	UpdatedDate    *time.Time `json:"updated_date"`
	Registrar      string     `json:"registrar"`
	NameServers    []string   `json:"name_servers"`
	Status         []string   `json:"status"`
	RawText        string     `json:"raw_text"`
	DaysRemaining  int        `json:"days_remaining"`
	HealthStatus   string     `json:"health_status"`
	Error          string     `json:"error,omitempty"`
}

// Multi-part TLD suffixes
var multiPartTLDs = map[string]bool{
	"com.cn": true, "net.cn": true, "org.cn": true, "gov.cn": true, "edu.cn": true,
	"com.hk": true, "org.hk": true, "net.hk": true, "idv.hk": true, "inc.hk": true, "ltd.hk": true,
	"co.uk": true, "org.uk": true, "me.uk": true, "ltd.uk": true, "plc.uk": true, "net.uk": true, "sch.uk": true, "ac.uk": true, "gov.uk": true, "nhs.uk": true, "police.uk": true,
	"com.tw": true, "org.tw": true, "net.tw": true, "idv.tw": true, "club.tw": true, "ebiz.tw": true, "game.tw": true,
	"co.jp": true, "or.jp": true, "ne.jp": true, "ac.jp": true, "ad.jp": true, "ed.jp": true, "go.jp": true, "gr.jp": true, "lg.jp": true,
	"com.ph": true, "net.ph": true, "org.ph": true, "ngo.ph": true, "edu.ph": true, "gov.ph": true,
	"com.au": true, "net.au": true, "org.au": true, "edu.au": true, "gov.au": true,
	"com.sg": true, "org.sg": true, "net.sg": true, "edu.sg": true, "gov.sg": true, "per.sg": true,
	"co.kr": true, "ne.kr": true, "or.kr": true, "re.kr": true, "pe.kr": true, "go.kr": true, "mil.kr": true, "ac.kr": true,
	"com.br": true, "net.br": true, "org.br": true, "dev.br": true,
	"com.mx": true, "org.mx": true, "net.mx": true, "edu.mx": true, "gob.mx": true,
	"co.id": true, "web.id": true, "or.id": true, "ac.id": true, "my.id": true, "biz.id": true, "net.id": true, "sch.id": true, "go.id": true,
	"com.my": true, "net.my": true, "org.my": true, "gov.my": true, "edu.my": true,
	"co.th": true, "in.th": true, "or.th": true, "ac.th": true, "go.th": true,
	"com.vn": true, "net.vn": true, "org.vn": true, "edu.vn": true, "gov.vn": true,
	"com.tr": true, "net.tr": true, "org.tr": true, "edu.tr": true, "gov.tr": true,
	"co.nz": true, "net.nz": true, "org.nz": true, "ac.nz": true, "govt.nz": true,
	"co.za": true, "net.za": true, "org.za": true, "web.za": true, "gov.za": true,
	"com.ar": true, "net.ar": true, "org.ar": true, "gob.ar": true,
	"com.pe": true, "net.pe": true, "org.pe": true, "gob.pe": true, "edu.pe": true,
	"com.co": true, "net.co": true, "org.co": true, "nom.co": true, "gov.co": true, "edu.co": true,
	"com.ve": true, "net.ve": true, "org.ve": true, "info.ve": true, "co.ve": true, "edu.ve": true, "gob.ve": true,
	"com.ua": true, "net.ua": true, "org.ua": true, "in.ua": true, "gov.ua": true, "edu.ua": true,
	"co.tz": true, "or.tz": true, "ac.tz": true, "go.tz": true, "ne.tz": true,
}

// GetRootDomain extracts the root (registered) domain name from a domain or subdomain string.
func GetRootDomain(domain string) string {
	domain = strings.TrimSpace(strings.ToLower(domain))
	domain = strings.TrimPrefix(domain, "http://")
	domain = strings.TrimPrefix(domain, "https://")
	if idx := strings.Index(domain, "/"); idx != -1 {
		domain = domain[:idx]
	}
	if idx := strings.Index(domain, ":"); idx != -1 {
		domain = domain[:idx]
	}

	punyDomain, err := idna.ToASCII(domain)
	if err != nil {
		punyDomain = domain
	}

	parts := strings.Split(punyDomain, ".")
	if len(parts) <= 2 {
		return punyDomain
	}

	lastTwo := parts[len(parts)-2] + "." + parts[len(parts)-1]
	if multiPartTLDs[lastTwo] {
		if len(parts) >= 3 {
			return parts[len(parts)-3] + "." + lastTwo
		}
		return punyDomain
	}

	return parts[len(parts)-2] + "." + parts[len(parts)-1]
}

// Map TLDs to WHOIS servers
var whoisServers = map[string]string{
	"com":            "whois.verisign-grs.com",
	"net":            "whois.verisign-grs.com",
	"org":            "whois.pir.org",
	"cn":             "whois.cnnic.cn",
	"com.cn":         "whois.cnnic.cn",
	"net.cn":         "whois.cnnic.cn",
	"org.cn":         "whois.cnnic.cn",
	"gov.cn":         "whois.cnnic.cn",
	"io":             "whois.nic.io",
	"co":             "whois.registry.co",
	"com.co":         "whois.registry.co",
	"net.co":         "whois.registry.co",
	"us":             "whois.nic.us",
	"cc":             "whois.nic.cc",
	"me":             "whois.nic.me",
	"info":           "whois.afilias.net",
	"biz":            "whois.biz",
	"top":            "whois.nic.top",
	"xyz":            "whois.nic.xyz",
	"dev":            "whois.nic.google",
	"app":            "whois.nic.google",
	"vip":            "whois.nic.vip",
	"club":           "whois.nic.club",
	"site":           "whois.nic.site",
	"tech":           "whois.nic.tech",
	"online":         "whois.nic.online",
	"hk":             "whois.hkirc.hk",
	"tw":             "whois.twnic.net.tw",
	"com.tw":         "whois.twnic.net.tw",
	"net.tw":         "whois.twnic.net.tw",
	"org.tw":         "whois.twnic.net.tw",
	"jp":             "whois.jprs.jp",
	"co.jp":          "whois.jprs.jp",
	"or.jp":          "whois.jprs.jp",
	"ne.jp":          "whois.jprs.jp",
	"ac.jp":          "whois.jprs.jp",
	"ru":             "whois.tcinet.ru",
	"uk":             "whois.nic.uk",
	"th":             "whois.thnic.co.th",
	"co.th":          "whois.thnic.co.th",
	"in.th":          "whois.thnic.co.th",
	"or.th":          "whois.thnic.co.th",
	"ac.th":          "whois.thnic.co.th",
	"go.th":          "whois.thnic.co.th",
	"br":             "whois.registro.br",
	"com.br":         "whois.registro.br",
	"net.br":         "whois.registro.br",
	"org.br":         "whois.registro.br",
	"dev.br":         "whois.registro.br",

	// Chinese IDN TLDs (Punycode)
	"xn--fiqs8s":     "whois.cnnic.cn",     // .中国
	"xn--fiqz9s":     "whois.cnnic.cn",     // .中國
	"xn--55qx5d":     "whois.cnnic.cn",     // .公司
	"xn--io0a7i":     "whois.cnnic.cn",     // .网络
	"xn--unup4y":     "whois.gtld.knet.cn", // .游戏
	"xn--czru2d":     "whois.gtld.knet.cn", // .商城
	"xn--hxb865b":    "whois.gtld.knet.cn", // .网店
	"xn--55qz5d":     "whois.gtld.knet.cn", // .商标
	"xn--vuq861b":    "whois.gtld.knet.cn", // .信息
	"xn--ses554g":    "whois.gtld.knet.cn", // .网址
	"xn--3ds443g":    "whois.gtld.knet.cn", // .在线
	"xn--fiq228c5hs": "whois.gtld.knet.cn", // .中文网
	"xn--6qq986b3xl": "whois.gtld.knet.cn", // .移动
}

type rdapEntity struct {
	ObjectClassName string        `json:"objectClassName"`
	Handle          string        `json:"handle"`
	Roles           []string      `json:"roles"`
	VcardArray      []interface{} `json:"vcardArray"`
	PublicIds       []struct {
		Type       string `json:"type"`
		Identifier string `json:"identifier"`
	} `json:"publicIds"`
}

type rdapResponse struct {
	Events []struct {
		EventAction string `json:"eventAction"`
		EventDate   string `json:"eventDate"`
	} `json:"events"`
	Entities    []rdapEntity `json:"entities"`
	Nameservers []struct {
		LDHName string `json:"ldhName"`
	} `json:"nameservers"`
	Status []string `json:"status"`
}

// TLDs that have no RDAP/socket WHOIS and require web-based lookup
var webWhoisTLDs = map[string]bool{
	"ph":     true,
	"com.ph": true,
	"net.ph": true,
	"org.ph": true,
}

// isWebWhoisTLD checks if the domain's TLD needs web-based WHOIS
func isWebWhoisTLD(domain string) bool {
	parts := strings.Split(domain, ".")
	if len(parts) >= 3 {
		twoPart := parts[len(parts)-2] + "." + parts[len(parts)-1]
		if webWhoisTLDs[twoPart] {
			return true
		}
	}
	if len(parts) >= 2 {
		tld := parts[len(parts)-1]
		if webWhoisTLDs[tld] {
			return true
		}
	}
	return false
}

var (
	lastGlobalQueryTime time.Time
	globalQueryMutex    sync.Mutex
)

// EnforceRateLimit enforces a 5-second delay between outgoing WHOIS requests to protect IP reputation
func EnforceRateLimit() {
	globalQueryMutex.Lock()
	defer globalQueryMutex.Unlock()

	if !lastGlobalQueryTime.IsZero() {
		elapsed := time.Since(lastGlobalQueryTime)
		if elapsed < 5*time.Second {
			time.Sleep(5*time.Second - elapsed)
		}
	}
	lastGlobalQueryTime = time.Now()
}

// QueryWhois tries RDAP first, then falls back to socket WHOIS protocol (using standard queue for web WHOIS)
func QueryWhois(domain string) (*WhoisResult, error) {
	return QueryWhoisWithOptions(domain, false)
}

// QueryWhoisInteractive is specifically used for front-end real-time customer queries, utilizing the temporary queue
func QueryWhoisInteractive(domain string) (*WhoisResult, error) {
	return QueryWhoisWithOptions(domain, true)
}

// QueryWhoisWithOptions executes WHOIS lookup with configurable interactive priority
func QueryWhoisWithOptions(domain string, isInteractive bool) (*WhoisResult, error) {
	// 避免频次过高：严格执行 5s 一次请求的限频保护
	EnforceRateLimit()

	domain = strings.TrimSpace(strings.ToLower(domain))
	// Clean up http:// or https:// or paths if user pasted full URL
	domain = strings.TrimPrefix(domain, "http://")
	domain = strings.TrimPrefix(domain, "https://")
	if idx := strings.Index(domain, "/"); idx != -1 {
		domain = domain[:idx]
	}
	if idx := strings.Index(domain, ":"); idx != -1 {
		domain = domain[:idx]
	}

	rootDomain := GetRootDomain(domain)

	res := &WhoisResult{
		DomainName: domain,
		RootDomain: rootDomain,
	}

	// 0. For TLDs with no RDAP/socket support (e.g. .ph), use web-based WHOIS
	if isWebWhoisTLD(rootDomain) {
		err := queryDotPH(rootDomain, res, isInteractive)
		res.DomainName = domain
		res.RootDomain = rootDomain
		if err == nil && res.ExpirationDate != nil {
			calculateDaysAndStatus(res)
			return res, nil
		}
		// If web WHOIS also failed, mark as check_failed or unregistered
		if res.ExpirationDate == nil {
			if isDomainNotFound(res.RawText) {
				res.HealthStatus = "unregistered"
				res.Error = fmt.Sprintf("域名未注册或已注销删除 (Domain not found in registry: %s)", rootDomain)
			} else {
				res.HealthStatus = "check_failed"
				if err != nil {
					res.Error = fmt.Sprintf("Web WHOIS query failed for .ph domain (%s): %v", rootDomain, err)
				}
			}
			return res, err
		}
	}

	// 1. Try RDAP Protocol first (HTTP REST standard) on rootDomain
	rdapErr := queryRDAP(rootDomain, res)
	res.DomainName = domain
	res.RootDomain = rootDomain
	if rdapErr == nil && res.ExpirationDate != nil {
		// If Registrar was not found in RDAP vCard, try fallback socket text parsing for registrar
		if res.Registrar == "" {
			if raw, err := socketQuery(rootDomain); err == nil {
				parseWhoisText(raw, res)
			}
		}
		calculateDaysAndStatus(res)
		return res, nil
	}

	// 2. Fall back to direct WHOIS TCP Socket Query on rootDomain
	raw, socketErr := socketQuery(rootDomain)
	if socketErr == nil && raw != "" {
		res.RawText = raw
		parseWhoisText(raw, res)
		res.DomainName = domain
		res.RootDomain = rootDomain
		if res.ExpirationDate != nil {
			calculateDaysAndStatus(res)
			return res, nil
		}
	}

	res.HealthStatus = "check_failed"
	if isDomainNotFound(res.RawText) || (rdapErr != nil && strings.Contains(rdapErr.Error(), "404")) {
		res.HealthStatus = "unregistered"
		res.Error = fmt.Sprintf("域名未注册或已注销删除 (Domain not found in registry: %s)", rootDomain)
	} else if rdapErr != nil && socketErr != nil {
		res.Error = fmt.Sprintf("RDAP error: %v; Socket WHOIS error: %v", rdapErr, socketErr)
	} else if rdapErr != nil {
		res.Error = fmt.Sprintf("RDAP error: %v (Socket WHOIS failed to parse expiration date)", rdapErr)
	} else {
		res.Error = "Failed to parse domain expiration date from WHOIS response"
	}

	return res, fmt.Errorf("%s", res.Error)
}

func isDomainNotFound(raw string) bool {
	if raw == "" {
		return false
	}
	lower := strings.ToLower(raw)
	return strings.Contains(lower, "domain not found") ||
		strings.Contains(lower, "no match for") ||
		strings.Contains(lower, "not found") ||
		strings.Contains(lower, "status: free") ||
		strings.Contains(lower, "no data found") ||
		strings.Contains(lower, "object does not exist") ||
		strings.Contains(lower, "no matching record") ||
		strings.Contains(lower, "is free") ||
		strings.Contains(lower, "available for registration") ||
		strings.Contains(lower, "domain is not registered") ||
		strings.Contains(lower, "not registered") ||
		strings.Contains(lower, "status: available") ||
		strings.Contains(lower, "has not been registered") ||
		strings.Contains(lower, "no entries found") ||
		strings.Contains(lower, "object not found")
}

func queryRDAP(domain string, res *WhoisResult) error {
	client := &http.Client{Timeout: 6 * time.Second}
	url := fmt.Sprintf("https://rdap.org/domain/%s", domain)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "GoDNS-Domain-Checker/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("RDAP return status: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var rdap rdapResponse
	if err := json.Unmarshal(body, &rdap); err != nil {
		return err
	}

	res.RawText = string(body)
	res.Status = rdap.Status

	for _, event := range rdap.Events {
		t, err := parseFlexTime(event.EventDate)
		if err == nil {
			switch event.EventAction {
			case "expiration":
				res.ExpirationDate = t
			case "registration":
				res.CreationDate = t
			case "last changed", "last update":
				res.UpdatedDate = t
			}
		}
	}

	// Extract Registrar from RDAP Entities
	for _, entity := range rdap.Entities {
		if contains(entity.Roles, "registrar") {
			if len(entity.VcardArray) > 1 {
				if vcards, ok := entity.VcardArray[1].([]interface{}); ok {
					for _, item := range vcards {
						if arr, ok := item.([]interface{}); ok && len(arr) >= 4 {
							if key, ok := arr[0].(string); ok && key == "fn" {
								if val, ok := arr[3].(string); ok && val != "" {
									res.Registrar = strings.TrimSpace(val)
									break
								}
							}
						}
					}
				}
			}
		}
	}

	for _, ns := range rdap.Nameservers {
		if ns.LDHName != "" {
			res.NameServers = append(res.NameServers, ns.LDHName)
		}
	}

	return nil
}

// queryDotPH queries WHOIS for .ph domains.
// 首选直接发起 HTTP 请求；当遇到 403、网络异常或 Cloudflare 质询时，间隔 5s 自动降级到无头浏览器任务队列 (超时 30s)。
// 前台即时查询进入临时队列响应，后台定时任务进入并发为 2 的标准队列。
func queryDotPH(domain string, res *WhoisResult, isInteractive bool) error {
	url := fmt.Sprintf("https://whois.dot.ph/whois?search=%s", domain)

	// 1. 首选：直接发起 HTTP 请求
	directHtml, httpErr := fetchDirectHTML(url)
	if httpErr == nil && !isCloudflareChallenge(directHtml) {
		if parseDotPHHtml(directHtml, res) && res.ExpirationDate != nil {
			return nil
		}
	}

	// 2. 当出现 403 等异常返回时，等待 5s 避免频次过高，然后降级到无头浏览器
	queueName := "标准队列(并发2)"
	if isInteractive {
		queueName = "前台临时队列"
	}
	log.Printf("[WHOIS] Direct HTTP for %s failed (%v), cooling down 5s and downgrading to headless browser via %s (timeout 30s)...",
		domain, httpErr, queueName)

	time.Sleep(5 * time.Second)

	// 3. 提交到无头浏览器任务队列（前台走临时队列，后台走并发为2的标准队列，每个任务超时30s）
	browserHtml, browserErr := FetchWithHeadlessBrowser(url, isInteractive)
	if browserErr == nil && browserHtml != "" {
		if parseDotPHHtml(browserHtml, res) && res.ExpirationDate != nil {
			log.Printf("[WHOIS] Headless browser successfully solved and parsed %s", domain)
			return nil
		}
		// Browser request returned HTML but failed to parse expiration date
		return fmt.Errorf("headless browser solved challenge but could not parse expiration date from response HTML (length: %d)", len(browserHtml))
	}

	// If browser fallback failed, clearly report both direct error and browser error
	if browserErr != nil {
		if httpErr != nil {
			return fmt.Errorf("direct HTTP failed (%v); headless browser fallback also failed: %w", httpErr, browserErr)
		}
		return fmt.Errorf("headless browser fallback failed: %w", browserErr)
	}

	return fmt.Errorf("failed to parse domain expiration date from whois.dot.ph response")
}

func isCloudflareChallenge(html string) bool {
	lower := strings.ToLower(html)
	return strings.Contains(lower, "just a moment...") ||
		strings.Contains(lower, "challenges.cloudflare.com") ||
		strings.Contains(lower, "cf-mitigated: challenge") ||
		strings.Contains(lower, "attention required! | cloudflare") ||
		strings.Contains(lower, "enable javascript and cookies to continue")
}

func fetchDirectHTML(url string) (string, error) {
	client := &http.Client{Timeout: 12 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return string(body), fmt.Errorf("whois.dot.ph returned status: %d", resp.StatusCode)
	}

	return string(body), nil
}

func parseDotPHHtml(html string, res *WhoisResult) bool {
	res.RawText = html

	// 1. Try matching specific moment() variables first
	// e.g.: var expiryDate = moment('2026-12-09T10:04:07Z').format(...)
	expiryVarRegex := regexp.MustCompile(`(?i)(?:expiryDate|expirationDate|expiry_date|expiration_date)\s*=\s*moment\('([^']+)'\)`)
	if match := expiryVarRegex.FindStringSubmatch(html); len(match) > 1 {
		if t, err := parseFlexTime(match[1]); err == nil {
			res.ExpirationDate = t
		}
	}

	createVarRegex := regexp.MustCompile(`(?i)(?:createDate|creationDate|created_date)\s*=\s*moment\('([^']+)'\)`)
	if match := createVarRegex.FindStringSubmatch(html); len(match) > 1 {
		if t, err := parseFlexTime(match[1]); err == nil {
			res.CreationDate = t
		}
	}

	updateVarRegex := regexp.MustCompile(`(?i)(?:updateDate|updatedDate|updated_date)\s*=\s*moment\('([^']+)'\)`)
	if match := updateVarRegex.FindStringSubmatch(html); len(match) > 1 {
		if t, err := parseFlexTime(match[1]); err == nil {
			res.UpdatedDate = t
		}
	}

	// 2. Fall back to positional moment('...') calls if named variables weren't matched
	// In whois.dot.ph, the calls appear in order: createDate (0), expiryDate (1), updateDate (2)
	momentRegex := regexp.MustCompile(`moment\('([^']+)'\)`)
	momentMatches := momentRegex.FindAllStringSubmatch(html, -1)
	if len(momentMatches) >= 2 && res.ExpirationDate == nil {
		for i, match := range momentMatches {
			if len(match) > 1 {
				t, err := parseFlexTime(match[1])
				if err == nil {
					switch i {
					case 0:
						if res.CreationDate == nil {
							res.CreationDate = t
						}
					case 1:
						if res.ExpirationDate == nil {
							res.ExpirationDate = t
						}
					case 2:
						if res.UpdatedDate == nil {
							res.UpdatedDate = t
						}
					}
				}
			}
		}
	} else if len(momentMatches) == 1 && res.ExpirationDate == nil {
		// Only one moment call present, assume it is expiry date
		if t, err := parseFlexTime(momentMatches[0][1]); err == nil {
			res.ExpirationDate = t
		}
	}

	// 3. Fall back to span elements e.g. <span id="expiry-date">...</span>
	if res.ExpirationDate == nil {
		spanExpRegex := regexp.MustCompile(`(?i)<span\s+id=["'](?:expiry|expiration)-date["']>([^<]+)</span>`)
		if matches := spanExpRegex.FindStringSubmatch(html); len(matches) > 1 {
			if t, err := parseFlexTime(strings.TrimSpace(matches[1])); err == nil {
				res.ExpirationDate = t
			}
		}
	}
	if res.CreationDate == nil {
		spanCreateRegex := regexp.MustCompile(`(?i)<span\s+id=["'](?:create|creation)-date["']>([^<]+)</span>`)
		if matches := spanCreateRegex.FindStringSubmatch(html); len(matches) > 1 {
			if t, err := parseFlexTime(strings.TrimSpace(matches[1])); err == nil {
				res.CreationDate = t
			}
		}
	}
	if res.UpdatedDate == nil {
		spanUpdateRegex := regexp.MustCompile(`(?i)<span\s+id=["'](?:update|updated)-date["']>([^<]+)</span>`)
		if matches := spanUpdateRegex.FindStringSubmatch(html); len(matches) > 1 {
			if t, err := parseFlexTime(strings.TrimSpace(matches[1])); err == nil {
				res.UpdatedDate = t
			}
		}
	}

	// 4. Fall back to explicit text labels if moment() calls weren't present
	if res.ExpirationDate == nil {
		expTextRegex := regexp.MustCompile(`(?i)(?:Expiration Date|Expiry Date|Expires on|Expires):\s*(?:<[^>]+>)?\s*([^\s<]+)`)
		if matches := expTextRegex.FindStringSubmatch(html); len(matches) > 1 {
			if t, err := parseFlexTime(matches[1]); err == nil {
				res.ExpirationDate = t
			}
		}
	}

	// Parse Registrar: "Registrar: NameCheap, Inc.<br>"
	registrarRegex := regexp.MustCompile(`(?i)Registrar:\s*([^<\n]+)`)
	if matches := registrarRegex.FindStringSubmatch(html); len(matches) > 1 {
		res.Registrar = strings.TrimSpace(matches[1])
	}

	// Parse Status: "Status:  Client Transfer Prohibited, OK<br>"
	statusRegex := regexp.MustCompile(`(?i)Status:\s*([^<\n]+)`)
	if matches := statusRegex.FindStringSubmatch(html); len(matches) > 1 {
		statusStr := strings.TrimSpace(matches[1])
		for _, s := range strings.Split(statusStr, ",") {
			s = strings.TrimSpace(s)
			if s != "" && !contains(res.Status, strings.ToLower(s)) {
				res.Status = append(res.Status, strings.ToLower(s))
			}
		}
	}

	// Parse Name Servers: "Name Server: ruth.ns.cloudflare.com"
	nsRegex := regexp.MustCompile(`(?i)Name\s*Server:\s*([^\s<\n]+)`)
	nsMatches := nsRegex.FindAllStringSubmatch(html, -1)
	for _, match := range nsMatches {
		if len(match) > 1 {
			ns := strings.TrimSpace(strings.ToUpper(match[1]))
			if ns != "" && !contains(res.NameServers, ns) {
				res.NameServers = append(res.NameServers, ns)
			}
		}
	}

	return res.ExpirationDate != nil
}

func socketQuery(domain string) (string, error) {
	parts := strings.Split(domain, ".")
	if len(parts) < 2 {
		return "", fmt.Errorf("invalid domain format")
	}

	tld := parts[len(parts)-1]
	if len(parts) >= 3 {
		twoPart := parts[len(parts)-2] + "." + parts[len(parts)-1]
		if server, ok := whoisServers[twoPart]; ok {
			return queryServer(server, domain)
		}
	}

	server, ok := whoisServers[tld]
	if !ok {
		server = "whois.iana.org"
	}

	return queryServer(server, domain)
}

func queryServer(server, domain string) (string, error) {
	conn, err := net.DialTimeout("tcp", server+":43", 8*time.Second)
	if err != nil {
		return "", err
	}
	defer conn.Close()

	_ = conn.SetDeadline(time.Now().Add(8 * time.Second))

	query := domain + "\r\n"
	if strings.Contains(server, "verisign") {
		query = "domain " + domain + "\r\n"
	} else if strings.Contains(server, "jprs") {
		query = domain + "/e\r\n"
	}

	_, err = conn.Write([]byte(query))
	if err != nil {
		return "", err
	}

	buf, err := io.ReadAll(conn)
	if err != nil {
		return "", err
	}

	return string(buf), nil
}

func parseWhoisText(raw string, res *WhoisResult) {
	lines := strings.Split(raw, "\n")

	// Enhanced regexes for Registrar & WHOIS fields
	expiryRegex := regexp.MustCompile(`(?i)(Registry Expiry Date|Expiration Date|Expiration Time|Expire Date|Expires On|expiry date|paid-till|Expires):\s*(.+)`)
	jprsRegex := regexp.MustCompile(`(?i)\[State\]\s*Connected\s*\(([^)]+)\)`)
	twRegex := regexp.MustCompile(`(?i)Record expires on\s*([^\s]+)`)

	createdRegex := regexp.MustCompile(`(?i)(Creation Date|Created On|Registration Time|Created):\s*(.+)`)
	updatedRegex := regexp.MustCompile(`(?i)(Updated Date|Last Updated On|Updated):\s*(.+)`)
	registrarRegex := regexp.MustCompile(`(?i)(Registrar|Sponsoring Registrar|Registrar Name|Registrar Organization):\s*(.+)`)
	nsRegex := regexp.MustCompile(`(?i)(Name Server|NS):\s*(.+)`)
	statusRegex := regexp.MustCompile(`(?i)(Domain Status|Status):\s*(.+)`)

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if res.ExpirationDate == nil {
			if matches := expiryRegex.FindStringSubmatch(line); len(matches) > 2 {
				if t, err := parseFlexTime(matches[2]); err == nil {
					res.ExpirationDate = t
				}
			} else if matches := jprsRegex.FindStringSubmatch(line); len(matches) > 1 {
				if t, err := parseFlexTime(matches[1]); err == nil {
					res.ExpirationDate = t
				}
			} else if matches := twRegex.FindStringSubmatch(line); len(matches) > 1 {
				if t, err := parseFlexTime(matches[1]); err == nil {
					res.ExpirationDate = t
				}
			}
		}

		if res.CreationDate == nil {
			if matches := createdRegex.FindStringSubmatch(line); len(matches) > 2 {
				if t, err := parseFlexTime(matches[2]); err == nil {
					res.CreationDate = t
				}
			}
		}

		if res.UpdatedDate == nil {
			if matches := updatedRegex.FindStringSubmatch(line); len(matches) > 2 {
				if t, err := parseFlexTime(matches[2]); err == nil {
					res.UpdatedDate = t
				}
			}
		}

		if res.Registrar == "" {
			if matches := registrarRegex.FindStringSubmatch(line); len(matches) > 2 {
				res.Registrar = strings.TrimSpace(matches[2])
			}
		}

		if matches := nsRegex.FindStringSubmatch(line); len(matches) > 2 {
			ns := strings.ToLower(strings.TrimSpace(matches[2]))
			if !contains(res.NameServers, ns) {
				res.NameServers = append(res.NameServers, ns)
			}
		}

		if matches := statusRegex.FindStringSubmatch(line); len(matches) > 2 {
			st := strings.TrimSpace(matches[2])
			if !contains(res.Status, st) {
				res.Status = append(res.Status, st)
			}
		}
	}
}

func parseFlexTime(val string) (*time.Time, error) {
	val = strings.TrimSpace(val)

	formats := []string{
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05.000Z",
		"2006-01-02T15:04:05.0Z",
		"2006-01-02 15:04:05 MST",
		"2006-01-02 15:04:05",
		"2006-01-02",
		"20060102",
		"02-Jan-2006",
		"02-01-2006",
		"02/01/2006",
		"2006.01.02",
		"02.01.2006",
		"2006/01/02",
	}

	for _, fmtStr := range formats {
		if t, err := time.Parse(fmtStr, val); err == nil {
			return &t, nil
		}
	}
	return nil, fmt.Errorf("unknown date format: %s", val)
}

func calculateDaysAndStatus(res *WhoisResult) {
	if res.ExpirationDate == nil {
		res.DaysRemaining = -1
		res.HealthStatus = "unknown"
		return
	}

	now := time.Now()
	duration := res.ExpirationDate.Sub(now)
	days := int(duration.Hours() / 24)
	res.DaysRemaining = days

	if days < 0 {
		res.HealthStatus = "expired"
	} else if days <= 30 {
		res.HealthStatus = "expiring_soon"
	} else {
		res.HealthStatus = "normal"
	}
}

func contains(arr []string, target string) bool {
	for _, item := range arr {
		if item == target {
			return true
		}
	}
	return false
}

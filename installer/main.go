// Wagner Pad installer
//
// Installs the Wagner Pad daemon + GoldHEN plugin on a PS4 running GoldHEN, over GoldHEN's FTP
// server (port 2121) and BinLoader (port 9090). No other software needed.
package main

import (
	"bufio"
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed files/wagnerpad.bin
var daemonBin []byte

//go:embed files/wagnerpad.prx
var pluginPrx []byte

const (
	version     = "1.0"
	ftpPort     = 2121
	loaderPort  = 9090
	daemonPath  = "/data/payloads/wagnerpad.bin"
	pluginPath  = "/data/GoldHEN/plugins/wagnerpad.prx"
	payloadsIni = "/data/GoldHEN/payloads.ini"
	pluginsIni  = "/data/GoldHEN/plugins.ini"
	stateDir    = "/data/onefamily"
	stopFile    = "/data/onefamily/onefamily.stop"
	logFile     = "/data/onefamily/onefamily.log"
)

var stdin = bufio.NewReader(os.Stdin)

func main() {
	fmt.Printf("\n  Wagner Pad installer v%s\n  GameSir G7 Pro (2.4G dongle) on PS4 with GoldHEN\n\n", version)

	uninstall := false
	ip := ""
	for _, a := range os.Args[1:] {
		switch {
		case a == "--uninstall" || a == "-u":
			uninstall = true
		case net.ParseIP(a) != nil:
			ip = a
		}
	}

	if ip == "" {
		ip = findPS4()
	}
	if ip == "" {
		fail("Could not find the PS4. Make sure GoldHEN is running and its FTP server is enabled\n  (GoldHEN Settings -> Server Settings -> FTP), then run this again.\n  You can also pass the IP: wagnerpad-installer 192.168.1.50")
	}

	fmt.Printf("  Connecting to PS4 at %s ...\n", ip)
	c, err := ftpConnect(ip)
	if err != nil {
		fail("FTP connection failed: %v", err)
	}
	defer c.close()

	if uninstall {
		doUninstall(c)
		return
	}

	// 1. Stop an already running Wagner Pad / OneFamily daemon (avoid two copies fighting over the dongle)
	runningStopped := stopRunningDaemon(c)

	// 2. Files
	step("Copying Wagner Pad daemon")
	c.mkdirAll("/data/payloads")
	must(c.stor(daemonPath, daemonBin))
	step("Copying Wagner Pad plugin")
	c.mkdirAll("/data/GoldHEN/plugins")
	must(c.stor(pluginPath, pluginPrx))

	// 3. Autorun
	step("Enabling autostart (payloads.ini)")
	old, _ := c.retr(payloadsIni)
	must(c.stor(payloadsIni, []byte(editPayloadsIni(string(old), true))))

	// 4. Plugin for all games
	step("Enabling plugin (plugins.ini)")
	old, _ = c.retr(pluginsIni)
	must(c.stor(pluginsIni, []byte(editPluginsIni(string(old), true))))

	// 5. Start it right now (no reboot)
	started := false
	if runningStopped {
		step("Starting Wagner Pad")
		logBefore, _ := c.retr(logFile)
		if err := sendPayload(ip, daemonBin); err != nil {
			fmt.Printf("    could not start it now (%v)\n", err)
		} else {
			started = waitForActivation(c, len(logBefore))
		}
	}

	fmt.Println()
	fmt.Println("  ===== Installed! =====")
	if started {
		fmt.Println("  Wagner Pad is running now (you should see \"Wagner Pad v1.0 activated\" on the TV).")
	} else {
		fmt.Println("  Restart the PS4 and load GoldHEN - Wagner Pad will start automatically.")
	}
	fmt.Println()
	fmt.Println("  Next:")
	fmt.Println("   1. Plug the GameSir 2.4G dongle into the PS4.")
	fmt.Println("   2. Set the controller switch to 2.4G and press the Home button.")
	fmt.Println("   3. When the PS4 asks \"Who is using this controller?\", pick your user with A.")
	fmt.Println()
	fmt.Println("  From now on it starts by itself every time GoldHEN loads.")
	pause()
}

// ---------------------------------------------------------------------------------------------
// install / uninstall helpers

func stopRunningDaemon(c *ftpConn) bool {
	if _, err := c.retr(logFile); err != nil {
		return true // never ran here
	}
	step("Stopping the running controller daemon")
	fmt.Println("    (press any button on the GameSir controller to make this faster)")
	c.mkdirAll(stateDir)
	_ = c.stor(stopFile, []byte("stop"))
	deadline := time.Now().Add(75 * time.Second)
	for time.Now().Before(deadline) {
		time.Sleep(1500 * time.Millisecond)
		fmt.Print(".")
		names, err := c.nlst(stateDir)
		if err != nil {
			continue
		}
		if !contains(names, "onefamily.stop") {
			fmt.Println(" stopped")
			time.Sleep(3 * time.Second)
			return true
		}
	}
	fmt.Println(" (it did not answer - maybe it was not running)")
	_ = c.dele(stopFile)
	return false
}

func waitForActivation(c *ftpConn, offset int) bool {
	for i := 0; i < 12; i++ {
		time.Sleep(1 * time.Second)
		data, err := c.retr(logFile)
		if err != nil || len(data) <= offset {
			continue
		}
		if bytes.Contains(data[offset:], []byte("Wagner Pad")) && bytes.Contains(data[offset:], []byte("activated")) {
			return true
		}
	}
	return false
}

func doUninstall(c *ftpConn) {
	stopRunningDaemon(c)
	step("Removing autostart and plugin entries")
	old, _ := c.retr(payloadsIni)
	must(c.stor(payloadsIni, []byte(editPayloadsIni(string(old), false))))
	old, _ = c.retr(pluginsIni)
	must(c.stor(pluginsIni, []byte(editPluginsIni(string(old), false))))
	step("Deleting files")
	_ = c.dele(daemonPath)
	_ = c.dele(pluginPath)
	fmt.Println("\n  Wagner Pad removed.")
	pause()
}

// payloads.ini: [AutoRun] section, lines "<path> = 1". Other OneFamily daemons are disabled (= 0),
// because two daemons fighting over the dongle break it.
func editPayloadsIni(src string, install bool) string {
	lines := splitLines(src)
	var out []string
	inAuto, haveAuto, haveOurs := false, false, false
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "[") {
			inAuto = strings.EqualFold(t, "[AutoRun]")
			if inAuto {
				haveAuto = true
			}
			out = append(out, l)
			continue
		}
		if inAuto && t != "" {
			path := strings.TrimSpace(strings.SplitN(t, "=", 2)[0])
			low := strings.ToLower(path)
			if strings.HasSuffix(low, "/wagnerpad.bin") {
				if install {
					out = append(out, daemonPath+" = 1")
					haveOurs = true
				}
				continue
			}
			if install && strings.Contains(low, "onefamily") {
				out = append(out, path+" = 0")
				continue
			}
		}
		out = append(out, l)
	}
	if install && !haveOurs {
		if !haveAuto {
			if len(out) > 0 && strings.TrimSpace(out[len(out)-1]) != "" {
				out = append(out, "")
			}
			out = append(out, "[AutoRun]")
		}
		// insert right after the [AutoRun] header
		for i, l := range out {
			if strings.EqualFold(strings.TrimSpace(l), "[AutoRun]") {
				out = append(out[:i+1], append([]string{daemonPath + " = 1"}, out[i+1:]...)...)
				break
			}
		}
	}
	return joinLines(out)
}

// plugins.ini: "[default]" section applies to all games. Keep exactly one wagnerpad.prx entry there.
func editPluginsIni(src string, install bool) string {
	bom := ""
	if strings.HasPrefix(src, "\xef\xbb\xbf") {
		bom = "\xef\xbb\xbf"
		src = strings.TrimPrefix(src, "\xef\xbb\xbf")
	}
	lines := splitLines(src)
	var out []string
	for _, l := range lines {
		if strings.HasSuffix(strings.ToLower(strings.TrimSpace(l)), "/wagnerpad.prx") {
			continue
		}
		out = append(out, l)
	}
	if install {
		found := false
		for i, l := range out {
			if strings.EqualFold(strings.TrimSpace(l), "[default]") {
				out = append(out[:i+1], append([]string{pluginPath}, out[i+1:]...)...)
				found = true
				break
			}
		}
		if !found {
			out = append([]string{"[default]", pluginPath, ""}, out...)
		}
	}
	// drop sections left empty by the removal
	out = dropEmptySections(out)
	if install && bom == "" {
		bom = "\xef\xbb\xbf"
	}
	return bom + joinLines(out)
}

func dropEmptySections(lines []string) []string {
	var res []string
	for i := 0; i < len(lines); i++ {
		t := strings.TrimSpace(lines[i])
		if strings.HasPrefix(t, "[") && !strings.EqualFold(t, "[default]") {
			j := i + 1
			empty := true
			for ; j < len(lines); j++ {
				tj := strings.TrimSpace(lines[j])
				if strings.HasPrefix(tj, "[") {
					break
				}
				if tj != "" {
					empty = false
				}
			}
			if empty {
				i = j - 1
				continue
			}
		}
		res = append(res, lines[i])
	}
	return res
}

func splitLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

func joinLines(l []string) string {
	for len(l) > 0 && strings.TrimSpace(l[len(l)-1]) == "" {
		l = l[:len(l)-1]
	}
	return strings.Join(l, "\n") + "\n"
}

func sendPayload(ip string, data []byte) error {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(ip, strconv.Itoa(loaderPort)), 5*time.Second)
	if err != nil {
		return fmt.Errorf("GoldHEN BinLoader (port %d) is not reachable", loaderPort)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(30 * time.Second))
	_, err = conn.Write(data)
	return err
}

// ---------------------------------------------------------------------------------------------
// PS4 discovery: scan the local /24 networks for GoldHEN's FTP server

func findPS4() string {
	fmt.Println("  Looking for the PS4 on your network ...")
	var subnets []string
	ifaces, _ := net.Interfaces()
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			ipn, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := ipn.IP.To4()
			if ip4 == nil || !ip4.IsPrivate() {
				continue
			}
			subnets = append(subnets, fmt.Sprintf("%d.%d.%d.", ip4[0], ip4[1], ip4[2]))
		}
	}
	var mu sync.Mutex
	var found []string
	var wg sync.WaitGroup
	sem := make(chan struct{}, 128)
	for _, sn := range unique(subnets) {
		for i := 1; i < 255; i++ {
			host := sn + strconv.Itoa(i)
			wg.Add(1)
			sem <- struct{}{}
			go func() {
				defer wg.Done()
				defer func() { <-sem }()
				if isGoldHEN(host) {
					mu.Lock()
					found = append(found, host)
					mu.Unlock()
				}
			}()
		}
	}
	wg.Wait()
	sort.Strings(found)
	switch len(found) {
	case 0:
		fmt.Print("  Not found automatically. Type the PS4 IP address (shown in GoldHEN's FTP notification): ")
		s, _ := stdin.ReadString('\n')
		s = strings.TrimSpace(s)
		if net.ParseIP(s) != nil {
			return s
		}
		return ""
	case 1:
		fmt.Printf("  Found PS4: %s\n", found[0])
		return found[0]
	default:
		fmt.Println("  Found several PS4s:")
		for i, f := range found {
			fmt.Printf("   %d) %s\n", i+1, f)
		}
		fmt.Print("  Pick one: ")
		s, _ := stdin.ReadString('\n')
		n, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil || n < 1 || n > len(found) {
			return ""
		}
		return found[n-1]
	}
}

func isGoldHEN(host string) bool {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.Itoa(ftpPort)), 700*time.Millisecond)
	if err != nil {
		return false
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(2 * time.Second))
	line, _ := bufio.NewReader(conn).ReadString('\n')
	fmt.Fprint(conn, "QUIT\r\n")
	return strings.HasPrefix(line, "220")
}

// ---------------------------------------------------------------------------------------------
// minimal FTP client (passive mode, binary)

type ftpConn struct {
	host string
	conn net.Conn
	r    *bufio.Reader
}

func ftpConnect(host string) (*ftpConn, error) {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.Itoa(ftpPort)), 5*time.Second)
	if err != nil {
		return nil, err
	}
	c := &ftpConn{host: host, conn: conn, r: bufio.NewReader(conn)}
	if code, msg, err := c.resp(); err != nil || code != 220 {
		return nil, fmt.Errorf("unexpected greeting %d %s %v", code, msg, err)
	}
	code, _, err := c.cmd("USER anonymous")
	if err != nil {
		return nil, err
	}
	if code == 331 {
		if code, _, err = c.cmd("PASS anonymous@"); err != nil {
			return nil, err
		}
	}
	if code != 230 && code != 202 {
		return nil, fmt.Errorf("login failed (%d)", code)
	}
	c.cmd("TYPE I")
	return c, nil
}

func (c *ftpConn) close() {
	c.cmd("QUIT")
	c.conn.Close()
}

func (c *ftpConn) resp() (int, string, error) {
	c.conn.SetReadDeadline(time.Now().Add(30 * time.Second))
	line, err := c.r.ReadString('\n')
	if err != nil {
		return 0, "", err
	}
	if len(line) < 4 {
		return 0, line, errors.New("short reply")
	}
	code, _ := strconv.Atoi(line[:3])
	if line[3] == '-' {
		end := line[:3] + " "
		for {
			l, err := c.r.ReadString('\n')
			if err != nil {
				return code, line, err
			}
			line += l
			if strings.HasPrefix(l, end) {
				break
			}
		}
	}
	return code, strings.TrimSpace(line), nil
}

func (c *ftpConn) cmd(s string) (int, string, error) {
	c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	if _, err := fmt.Fprintf(c.conn, "%s\r\n", s); err != nil {
		return 0, "", err
	}
	return c.resp()
}

var pasvRe = regexp.MustCompile(`(\d+),(\d+),(\d+),(\d+),(\d+),(\d+)`)

func (c *ftpConn) dataConn() (net.Conn, error) {
	code, msg, err := c.cmd("PASV")
	if err != nil {
		return nil, err
	}
	if code != 227 {
		return nil, fmt.Errorf("PASV refused: %s", msg)
	}
	m := pasvRe.FindStringSubmatch(msg)
	if m == nil {
		return nil, fmt.Errorf("bad PASV reply: %s", msg)
	}
	p1, _ := strconv.Atoi(m[5])
	p2, _ := strconv.Atoi(m[6])
	return net.DialTimeout("tcp", net.JoinHostPort(c.host, strconv.Itoa(p1*256+p2)), 5*time.Second)
}

func (c *ftpConn) stor(path string, data []byte) error {
	dc, err := c.dataConn()
	if err != nil {
		return err
	}
	code, msg, err := c.cmd("STOR " + path)
	if err != nil {
		dc.Close()
		return err
	}
	if code != 150 && code != 125 {
		dc.Close()
		return fmt.Errorf("cannot write %s: %s", path, msg)
	}
	dc.SetDeadline(time.Now().Add(120 * time.Second))
	_, werr := dc.Write(data)
	dc.Close()
	code, msg, err = c.resp()
	if werr != nil {
		return werr
	}
	if err != nil {
		return err
	}
	if code != 226 && code != 250 {
		return fmt.Errorf("write of %s failed: %s", path, msg)
	}
	return nil
}

func (c *ftpConn) retr(path string) ([]byte, error) {
	dc, err := c.dataConn()
	if err != nil {
		return nil, err
	}
	code, msg, err := c.cmd("RETR " + path)
	if err != nil {
		dc.Close()
		return nil, err
	}
	if code != 150 && code != 125 {
		dc.Close()
		return nil, fmt.Errorf("%s: %s", path, msg)
	}
	dc.SetDeadline(time.Now().Add(60 * time.Second))
	data, rerr := io.ReadAll(dc)
	dc.Close()
	c.resp()
	return data, rerr
}

func (c *ftpConn) nlst(dir string) ([]string, error) {
	dc, err := c.dataConn()
	if err != nil {
		return nil, err
	}
	code, msg, err := c.cmd("NLST " + dir)
	if err != nil {
		dc.Close()
		return nil, err
	}
	if code != 150 && code != 125 {
		dc.Close()
		return nil, fmt.Errorf("%s", msg)
	}
	dc.SetDeadline(time.Now().Add(20 * time.Second))
	data, _ := io.ReadAll(dc)
	dc.Close()
	c.resp()
	var names []string
	for _, l := range splitLines(string(data)) {
		l = strings.TrimSpace(l)
		if i := strings.LastIndex(l, "/"); i >= 0 {
			l = l[i+1:]
		}
		if l != "" {
			names = append(names, l)
		}
	}
	return names, nil
}

func (c *ftpConn) dele(path string) error {
	code, msg, err := c.cmd("DELE " + path)
	if err != nil {
		return err
	}
	if code != 250 {
		return fmt.Errorf("%s", msg)
	}
	return nil
}

func (c *ftpConn) mkdirAll(path string) {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	cur := ""
	for _, p := range parts {
		cur += "/" + p
		c.cmd("MKD " + cur)
	}
}

// ---------------------------------------------------------------------------------------------

func step(s string) { fmt.Printf("  - %s\n", s) }

func must(err error) {
	if err != nil {
		fail("%v", err)
	}
}

func fail(format string, a ...interface{}) {
	fmt.Printf("\n  ERROR: "+format+"\n", a...)
	pause()
	os.Exit(1)
}

func pause() {
	fmt.Print("\n  Press Enter to close.")
	stdin.ReadString('\n')
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

func unique(l []string) []string {
	m := map[string]bool{}
	var r []string
	for _, x := range l {
		if !m[x] {
			m[x] = true
			r = append(r, x)
		}
	}
	return r
}

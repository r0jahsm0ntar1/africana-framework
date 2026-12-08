// John 3:16
package securities

import (
    "io"
    "os"
    "fmt"
    "net"
    "time"
    "menus"
    "net/url"
    "utils"
    "regexp"
    "setups"
    "strconv"
    "strings"
    "banners"
    "bcolors"
    "os/exec"
    "net/http"
    "scriptures"
    "subprocess"
    "encoding/json"
    "path/filepath"
)

var Function string

var GeoAPIs = []string{
    "http://ip-api.com/json/%s",
    "https://ipinfo.io/%s/json",
    "https://freegeoip.app/json/%s",
}

type ConfigBackup struct {
    OriginalPath string
    BackupPath   string
    ServiceName  string
    RestartCmd   string
}

type IPGeoInfo struct {
    IP        string  `json:"ip"`
    ISP       string  `json:"isp"`
    Country   string  `json:"country"`
    Region    string  `json:"region"`
    City      string  `json:"city"`
    Latitude  float64 `json:"latitude"`
    Longitude float64 `json:"longitude"`
    ASN       string  `json:"asn"`
    Continent string  `json:"continent"`
}

type DNSLeakTestResult struct {
    Timestamp    string      `json:"timestamp"`
    Status       string      `json:"status"`
    TestType     string      `json:"test_type"`
    DNSServers   []DNSServer `json:"dns_servers"`
    LeakDetected bool        `json:"leak_detected"`
    TorCheck     TorResult   `json:"tor_check"`
}

type DNSServer struct {
    IP      string `json:"ip"`
    ISP     string `json:"isp,omitempty"`
    Country string `json:"country,omitempty"`
    ASN     string `json:"asn,omitempty"`
    ViaTor  bool   `json:"via_tor"`
}

type TorResult struct {
    IsUsingTor  bool   `json:"is_using_tor"`
    ExitIP      string `json:"exit_ip,omitempty"`
    ExitCountry string `json:"exit_country,omitempty"`
}

type stringMatcher struct {
    names  []string
    action func()
}

func configAlreadyConfigured(backupPath string) bool {
    _, err := os.Stat(backupPath)
    return err == nil
}

func Torsocks() {
    for {
        Input, err := utils.DisplayPrompt(subprocess.Version, "torsocks", Function)
        if err != nil {
            if err.Error() == "interrupted" {
                fmt.Printf("%s", "\n")
                break
            }
            break
        }

        Input = strings.TrimSpace(Input)
        buildParts := strings.Fields(strings.ToLower(Input))

        if len(buildParts) == 0 {
            continue
        }

        if executeCommand(Input) {
            continue
        }

        switch buildParts[0] {
        case "e", "q", "exit", "quit":
            os.Exit(0)
        case "0", "b", "back":
            return
        case "set":
            handleSetCommand(buildParts)
        case "unset", "delete":
            handleUnsetCommand(buildParts)
        case "run", "start", "launch", "exploit", "execute":
            executeFunction()
        default:
            utils.SystemShell(strings.ToLower(Input))
        }
    }
}

func executeCommand(cmd string) bool {
    commandGroups := []stringMatcher{
        {[]string{"? info", "h info", "help info"}, menus.HelpInfo},
        {[]string{"v", "version"}, banners.Version},
        {[]string{"s", "sleep"}, utils.Sleep},
        {[]string{"c", "cls", "clear", "cls screen", "clear screen", "screen cls", "screen clear"}, utils.ClearScreen},

        {[]string{"histo", "history", "show history", "log", "logs", "show log", "show logs"}, subprocess.ShowHistory},
        {[]string{"c junk", "c junks", "c output", "c outputs", "clear junk", "clear junks", "clear output", "clear outputs"}, utils.ClearJunks},
        {[]string{"c log", "c logs", "c history", "c histories", "clear log", "clear logs", "clear history", "clear histories"}, subprocess.ClearHistory},
        {[]string{"junk", "junks", "output", "outputs", "show junk", "show junks", "show output", "show outputs", "l junk", "l junks", "l output", "l outputs", "list junk", "list junks", "list output", "list outputs"}, utils.ListJunks},

        {[]string{"? run", "h run", "info run", "help run", "? exec", "h exec", "info exec", "help exec", "? launch", "h launch", "info launch", "help launch", "? exploit", "h exploit", "info exploit", "help exploit", "? execute", "h execute", "info execute", "help execute"}, menus.HelpInfoRun},

        {[]string{"set", "h set", "info set", "help set"}, menus.HelpInfoSet},
        {[]string{"use", "? use", "h use", "info use", "help use"}, menus.HelpInfoUse},

        {[]string{"tips", "h tips", "? tips", "info tips", "help tips"}, menus.HelpInfoTips},
        {[]string{"show", "? show", "h show", "info show", "help show"}, menus.HelpInfoShow},
        {[]string{"info list", "help list", "use list", "list"}, menus.HelpInfoList},
        {[]string{"h option", "? option", "h options", "? options", "info option", "help option", "info options", "help options"}, menus.HelpInfOptions},
        {[]string{"banner"}, banners.RandomBanners},
        {[]string{"g", "t", "guide", "tutorial"}, utils.BrowseTutorials},
        {[]string{"h", "?", "00", "help"}, menus.HelpInfoMenuZero},
        {[]string{"f", "use f", "features", "use features"}, menus.HelpInfoFeatures},

        {[]string{"info"}, func() { menus.HelpInfoTorsocks(Function) }},
        {[]string{"m", "menu"}, menus.MenuTwo},
        {[]string{"option", "options", "show option", "show options"}, func() { menus.TorsocksOptions(Function) }},
        {[]string{"func", "funcs", "functions", "show func", "list funcs", "show funcs", "show function", "list function", "list functions", "show functions", "module", "modules", "list module", "show module", "list modules", "show modules", "show all", "list all"}, func() { menus.ListTorsocksFunctions(Function) }},

        {[]string{"1", "run 1", "use 1", "exec 1", "start 1", "launch 1", "exploit 1", "execute 1", "run setups", "use setups", "exec setups", "start setups", "launch setups", "exploit setups", "execute setups"}, func() { AnonimityFunctions("setups") }},
        {[]string{"? 1", "info 1", "help 1", "setups", "info setups", "help setups"}, func() { menus.HelpInfoTorsocksSetups(Function) }},

        {[]string{"2", "run 2", "use 2", "exec 2", "start 2", "launch 2", "exploit 2", "execute 2", "run vanish", "use vanish", "exec vanish", "start vanish", "launch vanish", "exploit vanish", "execute vanish"}, func() { AnonimityFunctions("vanish") }},
        {[]string{"? 2", "info 2", "help 2", "vanish", "info vanish", "help vanish"}, func() { menus.HelpInfoTorsocksVanish(Function) }},

        {[]string{"3", "run 3", "use 3", "exec 3", "start 3", "launch 3", "exploit 3", "execute 3", "run status", "use status", "exec status", "start status", "launch status", "exploit status", "execute status"}, func() { AnonimityFunctions("status") }},
        {[]string{"? 3", "info 3", "help 3", "status", "info status", "help status"}, func() { menus.HelpInfoTorsocksStatus(Function) }},

        {[]string{"4", "run 4", "use 4", "exec 4", "start 4", "launch 4", "exploit 4", "execute 4", "run torip", "use torip", "exec torip", "start torip", "launch torip", "exploit torip", "execute torip"}, func() { AnonimityFunctions("torip") }},
        {[]string{"? 4", "info 4", "help 4", "torip", "info torip", "help torip"}, func() { menus.HelpInfoTorsocksTorIp(Function) }},

        {[]string{"5", "run 5", "use 5", "exec 5", "start 5", "launch 5", "exploit 5", "execute 5", "run chains", "use chains", "exec chains", "start chains", "launch chains", "exploit chains", "execute chains"}, func() { AnonimityFunctions("chains") }},
        {[]string{"? 5", "info 5", "help 5", "chains", "info chains", "help chains"}, func() { menus.HelpInfoTorsocksChains(Function) }},

        {[]string{"6", "run 6", "use 6", "exec 6", "start 6", "launch 6", "exploit 6", "execute 6", "run reload", "use reload", "exec reload", "start reload", "launch reload", "exploit reload", "execute reload"}, func() { AnonimityFunctions("reload") }},
        {[]string{"? 6", "info 6", "help 6", "reload", "info reload", "help reload"}, func() { menus.HelpInfoTorsocksReload(Function) }},

        {[]string{"7", "run 7", "use 7", "exec 7", "start 7", "launch 7", "exploit 7", "execute 7", "run exitnode", "use exitnode", "exec exitnode", "start exitnode", "launch exitnode", "exploit exitnode", "execute exitnode"}, func() { AnonimityFunctions("exitnode") }},
        {[]string{"? 7", "info 7", "help 7", "exitnode", "info exitnode", "help exitnode"}, func() { menus.HelpInfoTorsocksExitnode(Function) }},

        {[]string{"8", "run 8", "use 8", "exec 8", "start 8", "launch 8", "exploit 8", "execute 8", "run restore", "use restore", "exec restore", "start restore", "launch restore", "exploit restore", "execute restore"}, func() { AnonimityFunctions("restore") }},
        {[]string{"? 8", "info 8", "help 8", "restore", "info restore", "help restore"}, func() { menus.HelpInfoTorsocksRestore(Function) }},

        {[]string{"9", "run 9", "use 9", "exec 9", "start 9", "launch 9", "exploit 9", "execute 9", "run stop", "use stop", "exec stop", "start stop", "launch stop", "exploit stop", "execute stop"}, func() { AnonimityFunctions("stop") }},
        {[]string{"? 9", "info 9", "help 9", "stop", "info stop", "help stop"}, func() { menus.HelpInfoTorsocksStop(Function) }},

        {[]string{"10", "run 10", "use 10", "exec 10", "start 10", "launch 10", "exploit 10", "execute 10", "run verses", "use verses", "exec verses", "start verses", "launch verses", "exploit verses", "execute verses"}, scriptures.ScriptureNarrators},
        {[]string{"? 10", "verses", "info 10", "help 10", "info verses", "help verses"}, menus.HelpInfoVerses},
    }

    cmdLower := strings.ToLower(cmd)
    for _, group := range commandGroups {
        for _, name := range group.names {
            if name == cmdLower {
                group.action()
                return true
            }
        }
    }
    return false
}

func handleSetCommand(parts []string) {
    if len(parts) < 3 {
        menus.HelpInfoSet()
        return
    }
    key, value := parts[1], parts[2]
    setValues := map[string]*string{
        "func": &Function,
        "funcs": &Function,
        "module": &Function,
        "ssid": &utils.Ssid,
        "mode": &utils.NeMode,
        "function": &Function,
        "lhost": &utils.LHost,
        "lport": &utils.LPort,
        "hport": &utils.HPort,
        "rhost": &utils.RHost,
        "rhosts": &utils.RHost,
        "functions": &Function,
        "target": &utils.RHost,
        "distro": &utils.Distro,
        "targets": &utils.RHost,
        "proxy": &utils.Proxies,
        "script": &utils.Script,
        "name": &utils.BeefName,
        "output": &utils.SecLogs,
        "build": &utils.BuildName,
        "proxies": &utils.Proxies,
        "passwd": &utils.BeefPass,
        "gateway": &utils.GateWay,
        "fakedns": &utils.FakeDns,
        "spoofer": &utils.Spoofer,
        "venvname": &utils.VenvName,
        "outputlog": &utils.SecLogs,
        "toolsdir": &utils.ToolsDir,
        "ddosmode": &utils.DDosMode,
        "recondir": &utils.ReconDir,
        "password": &utils.PassWord,
        "protocol": &utils.Protocol,
        "listener": &utils.Listener,
        "outputlogs": &utils.SecLogs,
        "wordlist": &utils.WordsList,
        "listeners": &utils.Listener,
        "innericon": &utils.InnerIcon,
        "outericon": &utils.OuterIcon,
        "buildname": &utils.BuildName,
        "obfuscator": &utils.Obfuscator,
    }

    validKeys := make([]string, 0, len(setValues))
    for k := range setValues {
        validKeys = append(validKeys, k)
    }

    if ptr, exists := setValues[key]; exists {
        *ptr = value
        fmt.Printf("%s%s%s -> %s\n", bcolors.Cyan, strings.ToUpper(key), bcolors.Endc, value)
        return
    }

    var suggestions []string
    lowerInput := strings.ToLower(key)
    for _, cmd := range validKeys {
        lowerCmd := strings.ToLower(cmd)
        if strings.HasPrefix(lowerCmd, lowerInput) || strings.Contains(lowerCmd, lowerInput) || utils.Levenshtein(lowerInput, lowerCmd) <= 2 {
            suggestions = append(suggestions, cmd)
        }
    }

    if len(suggestions) > 0 {
        fmt.Printf("%s[!] %sKey '%s%s%s' is invalid. Did you mean one of these?%s\n\n", bcolors.Yellow, bcolors.Endc, bcolors.Bold, key, bcolors.Endc, bcolors.Endc)
        printColumns(suggestions, " -> ")
        fmt.Printf("%s", "\n")
        return
    }

    fmt.Printf("%s[!] %sKey '%s%s%s' is invalid. Available keys:%s\n\n", bcolors.Yellow, bcolors.Endc, bcolors.Bold, key, bcolors.Endc, bcolors.Endc)
    printColumns(validKeys, " -> ")
}

func handleUnsetCommand(parts []string) {
    if len(parts) < 2 {
        menus.HelpInfoSet()
        return
    }
    key := parts[1]
    unsetValues := map[string]*string{
        "func": &Function, "funcs": &Function, "module": &Function,
        "ssid": &utils.Ssid, "mode": &utils.NeMode, "function": &Function,
        "lhost": &utils.LHost, "lport": &utils.LPort, "hport": &utils.HPort,
        "rhost": &utils.RHost, "rhosts": &utils.RHost, "functions": &Function,
        "target": &utils.RHost, "distro": &utils.Distro, "targets": &utils.RHost,
        "proxy": &utils.Proxies, "script": &utils.Script, "output": &utils.SecLogs,
        "name": &utils.BeefName, "build": &utils.BuildName, "proxies": &utils.Proxies,
        "passwd": &utils.BeefPass, "gateway": &utils.GateWay, "fakedns": &utils.FakeDns,
        "spoofer": &utils.Spoofer, "outputlog": &utils.SecLogs, "toolsdir": &utils.ToolsDir,
        "ddosmode": &utils.DDosMode, "recondir": &utils.ReconDir, "password": &utils.PassWord,
        "protocol": &utils.Protocol, "listener": &utils.Listener, "outputlogs": &utils.SecLogs,
        "wordlist": &utils.WordsList, "listeners": &utils.Listener, "venvname": &utils.VenvName,
        "innericon": &utils.InnerIcon, "outericon": &utils.OuterIcon, "buildname": &utils.BuildName,
        "obfuscator": &utils.Obfuscator,
    }

    validKeys := make([]string, 0, len(unsetValues))
    for k := range unsetValues {
        validKeys = append(validKeys, k)
    }

    if ptr, exists := unsetValues[key]; exists {
        *ptr = utils.DefaultValues[key]
        fmt.Printf("%s -> %s\n", strings.ToUpper(key), "Null")
        return
    }

    var suggestions []string
    lowerInput := strings.ToLower(key)
    for _, cmd := range validKeys {
        lowerCmd := strings.ToLower(cmd)
        if strings.HasPrefix(lowerCmd, lowerInput) || strings.Contains(lowerCmd, lowerInput) || utils.Levenshtein(lowerInput, lowerCmd) <= 2 {
            suggestions = append(suggestions, cmd)
        }
    }

    if len(suggestions) > 0 {
        fmt.Printf("%s[!] %sKey '%s%s%s' is invalid. Did you mean one of these?%s\n\n", bcolors.Yellow, bcolors.Endc, bcolors.Bold, key, bcolors.Endc, bcolors.Endc)
        printColumns(suggestions, " -> ")
        fmt.Printf("%s", "\n")
        return
    }

    fmt.Printf("%s[!] %sKey '%s%s%s' is invalid. Available keys:%s\n\n", bcolors.Yellow, bcolors.Endc, bcolors.Bold, key, bcolors.Endc, bcolors.Endc)
    printColumns(validKeys, " - ")
}

func printColumns(items []string, prefix string) {
    maxWidth := 0
    for _, s := range items {
        if len(s) > maxWidth {
            maxWidth = len(s)
        }
    }
    maxWidth++

    cols := 5
    if len(items) < cols {
        cols = len(items)
    }
    for i := 0; i < len(items); i += cols {
        for j := 0; j < cols && i+j < len(items); j++ {
            fmt.Printf("%s%s%-*s%s", prefix, bcolors.Green, maxWidth, items[i+j], bcolors.Endc)
        }
        fmt.Printf("%s", "\n")
    }
}

func executeFunction() {
    if Function == "" {
        fmt.Printf("%s[!] No MODULE was set. Use 'show modules' for details.%s\n", bcolors.BrightRed, bcolors.Endc)
        return
    }
    AnonimityFunctions(Function)
}

func AnonimityFunctions(functionName string, args ...interface{}) {
    rootFunctions := []string{"vanish", "2", "stop", "9", "restore", "8", "reload", "6", "exitnode", "7"}
    for _, fn := range rootFunctions {
        if functionName == fn {
            if err := checkRootPrivileges(); err != nil {
                fmt.Printf("%s[!] %s%s\n", bcolors.BrightRed, err.Error(), bcolors.Endc)
                return
            }
            break
        }
    }

    if utils.Proxies != "" {
        menus.PrintSelected(menus.PrintOptions{
            IFACE:      utils.IFace,
            DISTRO:     utils.Distro,
            OUTPUTLOGS: utils.SecLogs,
            PROXIES:    utils.Proxies,
            FUNCTION:   functionName,
        }, true, false)

        if err := utils.SetProxy(utils.Proxies); err != nil {
            fmt.Printf("%s[!] Failed to set proxy: %v%s\n", bcolors.BrightRed, err, bcolors.Endc)
        }
    } else {
        menus.PrintSelected(menus.PrintOptions{
            IFACE:      utils.IFace,
            DISTRO:     utils.Distro,
            OUTPUTLOGS: utils.SecLogs,
            FUNCTION:   functionName,
        }, true, false)
    }

    activeInterface := utils.InterFace()

    commands := map[string]func(){
        "setups": func() {
            banners.GraphicsTorNet()
            setups.CheckMissing()
        },
        "vanish": func() {
            banners.GraphicsTorNet()
            if err := toR(activeInterface); err != nil {
                fmt.Printf("%s[!] Failed to configure Tor network: %v%s\n", bcolors.BrightRed, err, bcolors.Endc)
            }
            CheckLeakTest()
            TorStatus(0)
        },
        "status": func() {
            banners.GraphicsTorNet()
            CheckServiceStatus()
        },
        "torip": func() {
            banners.GraphicsTorNet()
            TorStatus(0)
        },
        "exitnode": func() {
            banners.GraphicsTorNet()
            //TorCircuit()
        },
        "restore": func() {
            banners.GraphicsTorNet()
            if err := ResetToDefault(false, false); err != nil {
                fmt.Printf("%s[!] Failed to reset: %v%s\n", bcolors.BrightRed, err, bcolors.Endc)
            }
        },
        "chains": func() {
            banners.GraphicsTorNet()
            subprocess.Run("tail -vf /var/log/privoxy/logfile")
        },
        "reload": func() {
            banners.GraphicsTorNet()
            if err := ConfigTorrc(); err != nil {
                fmt.Printf("%s[!] Failed to configure torrc: %v%s\n", bcolors.BrightRed, err, bcolors.Endc)
            }
            if err := ConfigFirewall(); err != nil {
                fmt.Printf("%s[!] Failed to configure firewall: %v%s\n", bcolors.BrightRed, err, bcolors.Endc)
            }
        },
        "stop": func() {
            banners.GraphicsTorNet()
            if err := KillTor(); err != nil {
                fmt.Printf("%s[!] Failed to stop Tor: %v%s\n", bcolors.BrightRed, err, bcolors.Endc)
            }
        },
        "1": func() { banners.GraphicsTorNet(); setups.CheckMissing() },
        "2": func() {
            banners.GraphicsTorNet()
            if err := toR(activeInterface); err != nil {
                fmt.Printf("%s[!] Failed to configure Tor network: %v%s\n", bcolors.BrightRed, err, bcolors.Endc)
            }
            CheckLeakTest()
            TorStatus(0)
        },
        "3": func() { banners.GraphicsTorNet(); CheckServiceStatus() },
        "4": func() { banners.GraphicsTorNet(); TorStatus(0)},
        //"5": func() { banners.GraphicsTorNet(); TorCircuit() },
        "6": func() {
            banners.GraphicsTorNet()
            if err := ResetToDefault(false, false); err != nil {
                fmt.Printf("%s[!] Failed to reset: %v%s\n", bcolors.BrightRed, err, bcolors.Endc)
            }
        },
        "7": func() {
            banners.GraphicsTorNet()
            subprocess.Run("tail -vf /var/log/privoxy/logfile")
        },
        "8": func() {
            banners.GraphicsTorNet()
            if err := ConfigTorrc(); err != nil {
                fmt.Printf("%s[!] Failed to configure torrc: %v%s\n", bcolors.BrightRed, err, bcolors.Endc)
            }
            if err := ConfigFirewall(); err != nil {
                fmt.Printf("%s[!] Failed to configure firewall: %v%s\n", bcolors.BrightRed, err, bcolors.Endc)
            }
            TorStatus(0)
        },
        "9": func() {
            banners.GraphicsTorNet()
            if err := KillTor(); err != nil {
                fmt.Printf("%s[!] Failed to stop Tor: %v%s\n", bcolors.BrightRed, err, bcolors.Endc)
            }
        },
    }

    textCommands := []string{"setups", "vanish", "status", "exitnode", "torip", "restore", "chains", "reload", "stop"}

    if action, exists := commands[functionName]; exists {
        action()
        return
    }

    if num, err := strconv.Atoi(functionName); err == nil {
        fmt.Printf("%s[!] Number %d is invalid. Valid numbers are 1-10.%s\n", bcolors.BrightRed, num, bcolors.Endc)
        menus.ListTorsocksFunctions(Function)
        return
    }

    lowerInput := strings.ToLower(functionName)
    for _, cmd := range textCommands {
        lowerCmd := strings.ToLower(cmd)
        if strings.HasPrefix(lowerCmd, lowerInput) || strings.Contains(lowerCmd, lowerInput) || utils.Levenshtein(lowerInput, lowerCmd) <= 2 {
            fmt.Printf("%s[!] Function '%s' is invalid. Did you mean '%s'?%s\n", bcolors.BrightYellow, functionName, cmd, bcolors.Endc)
            return
        }
    }

    fmt.Printf("%s[!] Module '%s' is invalid.%s\n", bcolors.BrightRed, functionName, bcolors.Endc)
    menus.ListTorsocksFunctions(Function)
}

func getTorUserID() string {
    torUsers := []string{"debian-tor", "tor", "_tor"}

    for _, user := range torUsers {
        cmd := exec.Command("id", "-u", user)
        output, err := cmd.Output()
        if err == nil {
            uid := strings.TrimSpace(string(output))
            if uid != "" {
                return uid
            }
        }
    }

    fmt.Printf("%s[!] Tor user not found! Defaulting to debian-tor%s\n", bcolors.BrightYellow, bcolors.Endc)
    return "debian-tor"
}

func getDNSUserID() string {
    dnsUsers := []string{"dnsmasq", "nobody", "systemd-resolve"}

    for _, user := range dnsUsers {
        cmd := exec.Command("id", "-u", user)
        output, err := cmd.Output()
        if err == nil {
            uid := strings.TrimSpace(string(output))
            if uid != "" {
                return uid
            }
        }
    }

    fmt.Printf("%s[!] DNS user not found, using nobody (UID 65534)%s\n", bcolors.BrightYellow, bcolors.Endc)
    return "65534"
}

func isTorRunning() bool {
    cmd := exec.Command("systemctl", "is-active", torUnit())
    output, err := cmd.Output()
    if err != nil {
        return false
    }
    return strings.TrimSpace(string(output)) == "active"
}

func waitForService(service string, maxAttempts int) error {
    for i := 0; i < maxAttempts; i++ {
        cmd := exec.Command("systemctl", "is-active", service)
        output, err := cmd.Output()
        if err == nil && strings.TrimSpace(string(output)) == "active" {
            return nil
        }
        time.Sleep(2 * time.Second)
    }
    return fmt.Errorf("service %s not ready after %d attempts", service, maxAttempts)
}

func serviceExists(service string) bool {
    cmd := exec.Command("systemctl", "list-unit-files", service)
    output, err := cmd.Output()
    if err != nil {
        return false
    }
    return strings.Contains(string(output), service)
}

func getSquidConfigPath() string {
    possiblePaths := []string{
        "/etc/squid/squid.conf",
        "/etc/squid3/squid.conf",
        "/opt/squid/etc/squid.conf",
        "/usr/local/etc/squid/squid.conf",
        "/usr/local/squid/etc/squid.conf",
    }

    for _, path := range possiblePaths {
        if _, err := os.Stat(path); err == nil {
            return path
        }
    }

    defaultPath := "/etc/squid/squid.conf"
    if err := os.MkdirAll("/etc/squid", 0755); err != nil {
        fmt.Printf("%s[!] Failed to create squid directory: %v%s\n", bcolors.BrightRed, err, bcolors.Endc)
        return defaultPath
    }
    return defaultPath
}

func checkRootPrivileges() error {
    if os.Geteuid() != 0 {
        return fmt.Errorf("this function requires root privileges. Please run with sudo or as root")
    }
    return nil
}

func toR(interfaceName string) error {
    fmt.Printf("%s[+] Configuring Tor network on interface: %s%s\n", bcolors.BrightMagenta, interfaceName, bcolors.Endc)

    if err := DisableIPv6(); err != nil {
        fmt.Printf("%s[!] Could not disable IPv6: %v%s\n", bcolors.BrightYellow, err, bcolors.Endc)
    }
    if err := DisableSystemdResolvedStub(); err != nil {
        fmt.Printf("%s[!] Could not disable resolved stub: %v%s\n", bcolors.BrightYellow, err, bcolors.Endc)
    }

    if err := ConfigureResolv(); err != nil {
        return fmt.Errorf("Failed to configure resolv.conf: %v\n", err)
    }

    if err := ConfigChangeMac(interfaceName); err != nil {
        fmt.Printf("%s[!] MAC changer issue (non-critical): %v%s\n", bcolors.BrightYellow, err, bcolors.Endc)
        if err := ChangeMacDirect(interfaceName); err != nil {
            fmt.Printf("%s[!] MAC randomization disabled (non-critical)%s\n", bcolors.BrightYellow, bcolors.Endc)
        }
    }

    if err := ConfigDhclient(); err != nil {
        return fmt.Errorf("Failed to configure dhclient: %v\n", err)
    }

    if err := ConfigDnsmasq(); err != nil {
        return fmt.Errorf("Failed to configure dnsmasq: %v\n", err)
    }

    if err := ConfigSquid(); err != nil {
        return fmt.Errorf("Failed to configure squid: %v\n", err)
    }

    if err := ConfigPrivoxy(); err != nil {
        return fmt.Errorf("Failed to configure privoxy: %v\n", err)
    }

    if err := ConfigTorrc(); err != nil {
        return fmt.Errorf("Failed to configure torrc: %v\n", err)
    }

    if err := StartTorServices(); err != nil {
        return fmt.Errorf("Failed to start Tor services: %v\n", err)
    }

    if err := ConfigFirewall(); err != nil {
        return fmt.Errorf("Failed to configure firewall: %v\n", err)
    }

    if err := CheckServiceStatus(); err != nil {
        fmt.Printf("%s[!] Service status check warning: %v%s\n", bcolors.BrightYellow, err, bcolors.Endc)
    }
    return nil
}

func torUnit() string {
    for _, u := range []string{"tor@default.service", "tor.service"} {
        cmd := exec.Command("systemctl", "list-unit-files", u)
        if err := cmd.Run(); err == nil {
            return u
        }
    }
    return "tor@default.service"
}

func ChangeMacDirect(interfaceName string) error {
    if interfaceName == "" {
        interfaceName = utils.InterFace()
    }

    if err := utils.LocateTool("macchanger"); err != nil {
        return fmt.Errorf("macchanger not found: %v\n", err)
    }

    commands := []string{
        fmt.Sprintf("sudo ip link set %s down", interfaceName),
        fmt.Sprintf("sudo macchanger -r %s", interfaceName),
        fmt.Sprintf("sudo ip link set %s up", interfaceName),
    }

    for _, cmdStr := range commands {
        cmd := exec.Command("bash", "-c", cmdStr)
        output, err := cmd.CombinedOutput()
        if err != nil {
            fmt.Printf("%s[!] MAC changer command failed: %s%s\n", bcolors.BrightRed, cmdStr, bcolors.Endc)
            return fmt.Errorf("Failed to change MAC: %v\n", err)
        }
        fmt.Printf("%s[+] %s%s\n", bcolors.BrightBlue, string(output), bcolors.Endc)
        time.Sleep(200 * time.Millisecond)
    }

    fmt.Printf("%s[+] MAC address changed for interface %s%s\n", bcolors.BrightGreen, interfaceName, bcolors.Endc)
    return nil
}

func ConfigChangeMac(interfaceName string) error {
    macchangerPath, err := exec.LookPath("macchanger")
    if err != nil {
        fmt.Printf("%s[!] macchanger not found, MAC address randomization disabled%s\n", bcolors.BrightYellow, bcolors.Endc)
        return nil
    }

    if interfaceName == "" {
        interfaceName = utils.InterFace()
    }

    if err := exec.Command("ip", "link", "show", interfaceName).Run(); err != nil {
        fmt.Printf("%s[!] Interface %s not found, using fallback%s\n", bcolors.BrightYellow, interfaceName, bcolors.Endc)
        interfaceName = utils.InterFace()
        if interfaceName == "eth0" {
            if err := exec.Command("ip", "link", "show", "eth0").Run(); err != nil {
                fmt.Printf("%s[!] No valid interface found, MAC changer will be skipped%s\n", bcolors.BrightYellow, bcolors.Endc)
                return nil
            }
        }
    }

    content := fmt.Sprintf(`
[Unit]
Description=Changes MAC for %%I
Wants=network-pre.target
After=network-pre.target

[Service]
Type=oneshot
ExecStart=%s -r %%I
RemainAfterExit=yes

[Install]
WantedBy=multi-user.target
`, macchangerPath)

    filePath := fmt.Sprintf("/etc/systemd/system/changemac@%s.service", interfaceName)

    if _, err := os.Stat(filePath); os.IsNotExist(err) {
        if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
            fmt.Printf("%s[!] Failed to create macchanger service: %v%s\n", bcolors.BrightYellow, err, bcolors.Endc)
            return nil
        }
        fmt.Printf("%s[+] Created macchanger systemd template: %s%s\n", bcolors.BrightGreen, filePath, bcolors.Endc)
    }

    if err := exec.Command("sudo", "systemctl", "daemon-reload").Run(); err != nil {
        fmt.Printf("%s[!] daemon-reload failed: %v%s\n", bcolors.BrightYellow, err, bcolors.Endc)
    }

    //instance := fmt.Sprintf("changemac@%s.service", interfaceName)
    //if err := exec.Command("sudo", "systemctl", "enable", instance).Run(); err != nil {
    //    fmt.Printf("%s[!] Could not enable %s: %v%s\n", bcolors.BrightYellow, instance, err, bcolors.Endc)
    //}

    return nil
}

func ConfigDhclient() error {
    if err := utils.LocateTool("dhclient"); err != nil {
        fmt.Printf("%s[!] dhclient not found, skipping configuration%s\n", bcolors.BrightYellow, bcolors.Endc)
        return nil
    }

    configPath := "/etc/dhcp/dhclient.conf"
    backupPath := configPath + ".bak_afr"

    if configAlreadyConfigured(backupPath) {
        fmt.Printf("%s[+] Dhclient already configured, skipping%s\n", bcolors.BrightCyan, bcolors.Endc)
        return nil
    }

    if _, err := os.Stat(configPath); err != nil {
        return nil
    }

    if err := os.MkdirAll("/etc/dhcp", 0755); err != nil {
        return fmt.Errorf("Failed to create dhcp directory: %v\n", err)
    }

    if err := exec.Command("sudo", "cp", configPath, backupPath).Run(); err != nil {
        return fmt.Errorf("Failed to backup dhclient.conf: %v\n", err)
    }

    filesToReplacements := map[string]map[string]string{
        configPath: {
            "#prepend domain-name-servers 127.0.0.1;": "prepend domain-name-servers 127.0.0.1;",
        },
    }
    utils.Editors(filesToReplacements)
    fmt.Printf("%s[+] Dhclient configured ...%s\n", bcolors.BrightGreen, bcolors.Endc)
    return nil
}

func ConfigDnsmasq() error {
    if err := utils.LocateTool("dnsmasq"); err != nil {
        fmt.Printf("%s[!] dnsmasq not found, skipping configuration%s\n", bcolors.BrightYellow, bcolors.Endc)
        return nil
    }

    configPath := "/etc/dnsmasq.conf"
    backupPath := configPath + ".bak_afr"

    if configAlreadyConfigured(backupPath) {
        fmt.Printf("%s[+] Dnsmasq already configured, skipping%s\n", bcolors.BrightCyan, bcolors.Endc)
        return nil
    }

    exec.Command("sudo", "systemctl", "stop", "dnsmasq").Run()
    time.Sleep(200 * time.Millisecond)

    if _, err := os.Stat(configPath); err == nil {
        if err := exec.Command("sudo", "cp", configPath, backupPath).Run(); err != nil {
            return fmt.Errorf("Failed to backup dnsmasq.conf: %v\n", err)
        }
    }

    filesToReplacements := map[string]map[string]string{
        configPath: {
            "#dhcp-ignore-names=tag:wpad-ignore": "\nport=53\nlisten-address=127.0.0.1\nbind-interfaces\nno-resolv\nserver=127.0.0.1#5353\ncache-size=1000",
        },
    }
    utils.Editors(filesToReplacements)
    fmt.Printf("%s[+] Dnsmasq configured to forward DNS to Tor (127.0.0.1:5353)%s\n", bcolors.BrightCyan, bcolors.Endc)
    return nil
}

func DisableSystemdResolvedStub() error {
    confPath := "/etc/systemd/resolved.conf"
    content, err := os.ReadFile(confPath)
    if err == nil && strings.Contains(string(content), "DNSStubListener=no") {
        fmt.Printf("%s[+] systemd-resolved stub listener already disabled%s\n", bcolors.BrightCyan, bcolors.Endc)
        return nil
    }

    newConf := `[Resolve]
DNSStubListener=no
`
    if err := os.WriteFile(confPath, []byte(newConf), 0644); err != nil {
        return fmt.Errorf("Failed to write resolved.conf: %v\n", err)
    }

    exec.Command("sudo", "systemctl", "stop", "systemd-resolved").Run()
    exec.Command("sudo", "systemctl", "disable", "systemd-resolved").Run()
    fmt.Printf("%s[+] systemd-resolved stub listener disabled%s\n", bcolors.BrightCyan, bcolors.Endc)
    return nil
}

func ConfigPrivoxy() error {
    if err := utils.LocateTool("privoxy"); err != nil {
        fmt.Printf("%s[!] privoxy not found, skipping configuration%s\n", bcolors.BrightYellow, bcolors.Endc)
        return nil
    }

    possiblePaths := []string{
        "/etc/privoxy/config",
        "/usr/local/etc/privoxy/config",
        "/opt/privoxy/etc/config",
    }

    configPath := ""
    for _, path := range possiblePaths {
        if _, err := os.Stat(path); err == nil {
            configPath = path
            break
        }
    }

    if configPath == "" {
        if err := os.MkdirAll("/etc/privoxy", 0755); err != nil {
            return fmt.Errorf("Failed to create privoxy directory: %v\n", err)
        }
        configPath = "/etc/privoxy/config"
    }

    backupPath := configPath + ".bak_afr"
    if configAlreadyConfigured(backupPath) {
        fmt.Printf("%s[+] Privoxy already configured, skipping%s\n", bcolors.BrightCyan, bcolors.Endc)
        return nil
    }

    if _, err := os.Stat(configPath); err == nil {
        if err := exec.Command("sudo", "cp", configPath, backupPath).Run(); err != nil {
            return fmt.Errorf("Failed to backup privoxy config: %v\n", err)
        }
    }

    filesToReplacements := map[string]map[string]string{
        configPath: {
            "#hide-console": "forward-socks5t / 127.0.0.1:9050 . \ndebug 1 # Log the destination for each request. See also debug 1024. \ndebug 2 # show each connection status \ndebug 1024 # Log the destination for requests Privoxy didn't let through, and the reason why. \ndebug 4096 # Startup banner and warnings.",
        },
    }
    utils.Editors(filesToReplacements)
    fmt.Printf("%s[+] Privoxy configured to use Tor (127.0.0.1:9050)%s\n", bcolors.BrightBlue, bcolors.Endc)
    return nil
}

func ConfigSquid() error {
    if err := utils.LocateTool("squid"); err != nil {
        fmt.Printf("%s[!] squid not found, skipping configuration%s\n", bcolors.BrightYellow, bcolors.Endc)
        return nil
    }

    configPath := getSquidConfigPath()
    backupPath := configPath + ".bak_afr"

    if configAlreadyConfigured(backupPath) {
        fmt.Printf("%s[+] Squid already configured, skipping%s\n", bcolors.BrightCyan, bcolors.Endc)
        return nil
    }

    if _, err := os.Stat(configPath); err == nil {
        if err := exec.Command("sudo", "cp", configPath, backupPath).Run(); err != nil {
            return fmt.Errorf("Failed to backup squid config: %v\n", err)
        }
    }

    filesToReplacements := map[string]map[string]string{
        configPath: {
            "http_port 3128": "http_port 3128\nforwarded_for off\nacl ftp proto FTP\nnever_direct allow all\nalways_direct allow ftp\nshutdown_lifetime 0 seconds\nhttpd_suppress_version_string on\ncache_peer 127.0.0.1 parent 8118 7 no-query default no-digest no-netdb-exchange",
        },
    }
    utils.Editors(filesToReplacements)
    fmt.Printf("%s[+] Squid configured to use Privoxy (127.0.0.1:8118)%s\n", bcolors.BrightBlue, bcolors.Endc)
    return nil
}

func ConfigTorrc() error {
    if err := utils.LocateTool("tor"); err != nil {
        return fmt.Errorf("tor not found: %v\n", err)
    }

    possiblePaths := []string{
        "/etc/tor/torrc",
        "/usr/local/etc/tor/torrc",
        "/opt/tor/etc/torrc",
    }

    torrcPath := ""
    for _, path := range possiblePaths {
        if _, err := os.Stat(path); err == nil {
            torrcPath = path
            break
        }
    }

    if torrcPath == "" {
        if err := os.MkdirAll("/etc/tor", 0755); err != nil {
            return fmt.Errorf("Failed to create tor directory: %v\n", err)
        }
        torrcPath = "/etc/tor/torrc"
    }

    backupPath := torrcPath + ".bak_afr"
    if configAlreadyConfigured(backupPath) {
        fmt.Printf("%s[+] Torrc already configured, skipping%s\n", bcolors.BrightCyan, bcolors.Endc)
        return nil
    }

    fmt.Printf("%s[+] Configuring torrc at %s%s\n", bcolors.BrightMagenta, torrcPath, bcolors.Endc)

    if _, err := os.Stat(torrcPath); err == nil {
        if err := exec.Command("sudo", "cp", torrcPath, backupPath).Run(); err != nil {
            return fmt.Errorf("Failed to create backup: %v\n", err)
        }
    }

    filesToReplacements := map[string]map[string]string{
        torrcPath: {
            "#PublishServerDescriptor 0": "#PublishServerDescriptor 0\n\nVirtualAddrNetwork 10.192.0.0/10\nAutomapHostsOnResolve 1\nTransPort 9040\nDNSPort 5353\nCookieAuthentication 1\nSocksPort 9050",
        },
    }
    utils.Editors(filesToReplacements)
    fmt.Printf("%s[+] Torrc configured ...%s\n", bcolors.BrightMagenta, bcolors.Endc)
    return nil
}

func ConfigureResolv() error {
    resolvContent := `# Generated by africana-framework - DNS forced through Tor
nameserver 127.0.0.1
options timeout:1
options attempts:2
`

    backupPath := "/etc/resolv.conf.bak_afr"
    if configAlreadyConfigured(backupPath) {
        fmt.Printf("%s[+] Resolv.conf already configured for Tor DNS%s\n", bcolors.BrightCyan, bcolors.Endc)
        return nil
    }

    content, err := os.ReadFile("/etc/resolv.conf")
    if err != nil {
        return CreateResolvConf()
    }

    if strings.Contains(string(content), "DNS forced through Tor") {
        fmt.Printf("%s[+] Resolv.conf already configured for Tor DNS%s\n", bcolors.BrightCyan, bcolors.Endc)
        return nil
    }

    fmt.Printf("%s[+] Configuring resolv.conf to force DNS through Tor%s\n", bcolors.BrightCyan, bcolors.Endc)

    if err := exec.Command("sudo", "cp", "/etc/resolv.conf", backupPath).Run(); err != nil {
        fmt.Printf("%s[!] Failed to create backup: %v%s\n", bcolors.BrightYellow, err, bcolors.Endc)
    }

    exec.Command("sudo", "chattr", "-i", "/etc/resolv.conf").Run()
    if err := os.WriteFile("/etc/resolv.conf", []byte(resolvContent), 0644); err != nil {
        return fmt.Errorf("Failed to write resolv.conf: %v\n", err)
    }

    fmt.Printf("%s[+] Resolv.conf configured to use Tor DNS%s\n", bcolors.BrightGreen, bcolors.Endc)
    return nil
}

func CreateResolvConf() error {
    fmt.Printf("%s[+] Missing resolv.conf. Creating default ...%s\n", bcolors.BrightWhite, bcolors.Endc)

    content := `# Generated by africana-framework - DNS forced through Tor
nameserver 127.0.0.1
options timeout:1
options attempts:2
`
    if err := os.MkdirAll("/etc", 0755); err != nil {
        return fmt.Errorf("Failed to create /etc directory: %v\n", err)
    }

    exec.Command("sudo", "chattr", "-i", "/etc/resolv.conf").Run()
    if err := os.WriteFile("/etc/resolv.conf", []byte(content), 0644); err != nil {
        return fmt.Errorf("Failed to create resolv.conf: %v\n", err)
    }
    exec.Command("sudo", "chattr", "+i", "/etc/resolv.conf").Run()

    fmt.Printf("%s[+] resolv.conf created ...%s\n", bcolors.BrightGreen, bcolors.Endc)
    return nil
}

func StartTorServices() error {
    fmt.Printf("%s[+] Starting Tor services ...%s\n", bcolors.BrightMagenta, bcolors.Endc)

    activeInterface := utils.InterFace()
    fmt.Printf("%s[+] Active interface detected: %s%s\n", bcolors.BrightBlue, activeInterface, bcolors.Endc)

    macchangerInstalled := true
    if err := utils.LocateTool("macchanger"); err != nil {
        macchangerInstalled = false
        fmt.Printf("%s[!] macchanger not found, skipping MAC address randomization%s\n", bcolors.BrightYellow, bcolors.Endc)
    }

    services := []string{
        torUnit(),
        "dnsmasq.service",
        "privoxy.service",
        "squid.service",
    }

    if macchangerInstalled {
        macService := fmt.Sprintf("changemac@%s.service", activeInterface)
        if serviceExists(macService) {
            services = append([]string{macService}, services...)
        } else {
            fmt.Printf("%s[!] %s not registered with systemd, skipping%s\n", bcolors.BrightYellow, macService, bcolors.Endc)
        }
    }

    for _, service := range services {
        exec.Command("sudo", "systemctl", "stop", service).Run()
        time.Sleep(100 * time.Millisecond)
    }

    for _, service := range services {
        if !serviceExists(service) {
            fmt.Printf("%s[!] Service %s not found, skipping%s\n", bcolors.BrightYellow, service, bcolors.Endc)
            continue
        }

        if err := exec.Command("sudo", "systemctl", "restart", service).Run(); err != nil {
            if strings.Contains(service, "changemac") {
                fmt.Printf("%s[!] MAC changer service failed (non-critical): %v%s\n", bcolors.BrightYellow, err, bcolors.Endc)
                continue
            }
            return fmt.Errorf("Failed to start %s: %v", service, err)
        }

        if !strings.Contains(service, "changemac") {
            if err := waitForService(service, 10); err != nil {
                return fmt.Errorf("service %s Failed to start", service)
            }
        }
        time.Sleep(500 * time.Millisecond)
    }

    fmt.Printf("%s[+] Waiting for Tor to fully initialize (10 seconds) ...%s\n", bcolors.BrightMagenta, bcolors.Endc)
    time.Sleep(10 * time.Second)

    if !isTorRunning() {
        return fmt.Errorf("Tor is not running properly after startup")
    }

    fmt.Printf("%s[+] Tor services Up and running ...%s\n", bcolors.BrightGreen, bcolors.Endc)
    return nil
}

func CheckServiceStatus() error {
    activeInterface := utils.InterFace()

    services := []string{
        "dnsmasq.service",
        "squid.service",
        "privoxy.service",
        torUnit(),
        fmt.Sprintf("changemac@%s.service", activeInterface),
    }

    fmt.Printf("\n%s%s[*] %sChecking service status ...\n", bcolors.Bold, bcolors.BrightBlue, bcolors.Endc)

    var failedServices []string
    for _, service := range services {
        cmd := exec.Command("systemctl", "is-active", service)
        output, _ := cmd.Output()
        status := strings.TrimSpace(string(output))

        if status == "active" {
            fmt.Printf("    - %s%s%s is running ...\n", bcolors.Green, service, bcolors.Endc)
        } else {
            fmt.Printf("    - %s%s%s is not running ...\n", bcolors.Red, service, bcolors.Endc)
            failedServices = append(failedServices, service)
        }
    }
    fmt.Printf("%s%s[*] %sDone ...\n\n", bcolors.Bold, bcolors.BrightBlue, bcolors.Endc)

    if len(failedServices) > 0 {
        return fmt.Errorf("following services are not running: %s", strings.Join(failedServices, ", "))
    }
    return nil
}

func ConfigFirewall() error {
    fmt.Printf("%s[+] Backing up Iptables%s\n", bcolors.BrightRed, bcolors.Endc)

    FirewallOff, FirewallOn := CheckDefaultRules()
    if FirewallOn != "" {
        return fmt.Errorf("%s\nCan't execute %siptables-save%s. See the reason below.\n%s%s%s",
            bcolors.BrightRed, bcolors.BrightBlue, bcolors.Endc, bcolors.BrightRed, FirewallOn, bcolors.Endc)
    }

    if strings.TrimSpace(FirewallOff) == "0" {
        fmt.Printf("%s[+] Default rules are configured, skipping backup%s\n", bcolors.BrightRed, bcolors.Endc)
    } else {
        fmt.Printf("%s[+] Saving default firewall rules ...%s\n", bcolors.BrightRed, bcolors.Endc)
        cmd := exec.Command("bash", "-c", "sudo iptables-save > /etc/iptables_rules_torsocks.bak")
        if err := cmd.Run(); err != nil {
            return fmt.Errorf("Failed to save iptables rules: %v\n", err)
        }
        fmt.Printf("%s[+] Done saving firewall rules%s\n", bcolors.BrightGreen, bcolors.Endc)
    }

    if err := SetTorIptablesRules(); err != nil {
        return err
    }

    return nil
}

func DisableIPv6() error {
    if _, err := os.Stat("/proc/sys/net/ipv6"); err != nil {
        fmt.Printf("%s[+] IPv6 not present, nothing to disable%s\n", bcolors.BrightRed, bcolors.Endc)
        return nil
    }

    cmd := exec.Command("bash", "-c",
        "sudo sysctl -w net.ipv6.conf.all.disable_ipv6=1 && "+
            "sudo sysctl -w net.ipv6.conf.default.disable_ipv6=1 && "+
            "sudo sysctl -w net.ipv6.conf.lo.disable_ipv6=1")
    if err := cmd.Run(); err != nil {
        return fmt.Errorf("Failed to disable IPv6: %v\n", err)
    }

    sysctlConf := "/etc/sysctl.d/99-africana-disable-ipv6.conf"
    content := "net.ipv6.conf.all.disable_ipv6=1\nnet.ipv6.conf.default.disable_ipv6=1\nnet.ipv6.conf.lo.disable_ipv6=1\n"
    if err := os.WriteFile(sysctlConf, []byte(content), 0644); err != nil {
        fmt.Printf("%s%s[!] %sCould not persist IPv6 disable: %s%v%s ...\n", bcolors.Bold, bcolors.Red, bcolors.Endc, bcolors.Red, err, bcolors.Endc)
    }

    fmt.Printf("%s[+] IPv6 disabled (leak path closed)%s\n", bcolors.BrightGreen, bcolors.Endc)
    return nil
}

func SetTorIptablesRules() error {
    torUID := getTorUserID()
    dnsmasqUID := getDNSUserID()

    transPort := "9040"
    dnsPort := "5353"
    virtAddr := "10.192.0.0/10"

    fmt.Printf("%s%s[+] %sSetting up Tor iptables rules ...", bcolors.Bold, bcolors.Green, bcolors.Endc)

    commands := []string{
        "iptables -P INPUT ACCEPT",
        "iptables -P FORWARD ACCEPT",
        "iptables -P OUTPUT ACCEPT",
        "iptables -F",
        "iptables -X",
        "iptables -Z",
        "iptables -t nat -F",
        "iptables -t nat -X",
        "iptables -t mangle -F",
        "iptables -t mangle -X",
        "iptables -t raw -F",
        "iptables -t raw -X",

        fmt.Sprintf("iptables -A OUTPUT -m owner --uid-owner %s -j ACCEPT", torUID),
        fmt.Sprintf("iptables -t nat -A OUTPUT -m owner --uid-owner %s -j RETURN", torUID),
        fmt.Sprintf("iptables -A OUTPUT -p udp --dport 53 -m owner --uid-owner %s -j ACCEPT", dnsmasqUID),
        fmt.Sprintf("iptables -A OUTPUT -p tcp --dport 53 -m owner --uid-owner %s -j ACCEPT", dnsmasqUID),
        fmt.Sprintf("iptables -t nat -A OUTPUT -m owner --uid-owner %s -j RETURN", dnsmasqUID),

        "iptables -A INPUT -i lo -j ACCEPT",
        "iptables -A OUTPUT -o lo -j ACCEPT",
        "iptables -A FORWARD -i lo -j ACCEPT",
        "iptables -A FORWARD -o lo -j ACCEPT",
        "iptables -A INPUT -m state --state ESTABLISHED,RELATED -j ACCEPT",
        "iptables -A OUTPUT -m state --state ESTABLISHED,RELATED -j ACCEPT",
        "iptables -A FORWARD -m state --state ESTABLISHED,RELATED -j ACCEPT",

        fmt.Sprintf("iptables -t nat -A OUTPUT -p tcp --dport %s -j RETURN", transPort),
        "iptables -t nat -A OUTPUT -p tcp --dport 9050 -j RETURN",
        "iptables -t nat -A OUTPUT -p tcp --dport 9051 -j RETURN",
        "iptables -t nat -A OUTPUT -p tcp --dport 5353 -j RETURN",
        "iptables -t nat -A OUTPUT -p udp --dport 5353 -j RETURN",
        "iptables -t nat -A OUTPUT -p tcp --dport 8118 -j RETURN",
        "iptables -t nat -A OUTPUT -p tcp --dport 3128 -j RETURN",

        "iptables -t nat -A OUTPUT -d 127.0.0.0/8 -j RETURN",
        "iptables -t nat -A OUTPUT -d 10.0.0.0/8 -j RETURN",
        "iptables -t nat -A OUTPUT -d 172.16.0.0/12 -j RETURN",
        "iptables -t nat -A OUTPUT -d 192.168.0.0/16 -j RETURN",
        "iptables -t nat -A OUTPUT -d 169.254.0.0/16 -j RETURN",
        "iptables -t nat -A OUTPUT -d " + virtAddr + " -j RETURN",
        "iptables -t nat -A OUTPUT -d 224.0.0.0/4 -j RETURN",
        "iptables -t nat -A OUTPUT -d 240.0.0.0/4 -j RETURN",

        "iptables -t nat -A OUTPUT -p udp --dport 53 -j REDIRECT --to-ports " + dnsPort,
        "iptables -t nat -A OUTPUT -p tcp --dport 53 -j REDIRECT --to-ports " + dnsPort,
        "iptables -t nat -A OUTPUT -p tcp --syn -j REDIRECT --to-ports " + transPort,

        "iptables -A OUTPUT -p tcp --dport 443 -j ACCEPT",
        "iptables -A OUTPUT -p tcp --dport 80 -j ACCEPT",
        "iptables -A OUTPUT -p tcp --dport 9030 -j ACCEPT",
        "iptables -A OUTPUT -p tcp --dport 9001 -j ACCEPT",
        "iptables -A OUTPUT -p tcp --dport 9040 -j ACCEPT",
        "iptables -A OUTPUT -p tcp --dport 9050 -j ACCEPT",
        "iptables -A OUTPUT -p tcp --dport 9051 -j ACCEPT",
        "iptables -A OUTPUT -p tcp --dport 8118 -j ACCEPT",
        "iptables -A OUTPUT -p tcp --dport 3128 -j ACCEPT",
        "iptables -A OUTPUT -p tcp --dport 5353 -j ACCEPT",
        "iptables -A OUTPUT -p udp --dport 5353 -j ACCEPT",

        "iptables -A INPUT -p udp --sport 53 -j ACCEPT",
        "iptables -A INPUT -p tcp --sport 53 -j ACCEPT",
        "iptables -A OUTPUT -p icmp -j ACCEPT",
        "iptables -A INPUT -p icmp -j ACCEPT",

        "iptables -A OUTPUT -m state --state INVALID -j DROP",
        "iptables -A FORWARD -m state --state INVALID -j DROP",

        "iptables -P INPUT DROP",
        "iptables -P FORWARD DROP",
        "iptables -P OUTPUT DROP",
    }

    var lastError error
    successCount := 0
    totalCommands := len(commands)

    for i, cmdStr := range commands {
        if strings.TrimSpace(cmdStr) == "" {
            continue
        }

        cmd := exec.Command("bash", "-c", "sudo "+cmdStr)
        output, err := cmd.CombinedOutput()
        if err != nil {
            if !strings.Contains(string(output), "No chain/target/match") &&
                !strings.Contains(string(output), "Bad rule") &&
                !strings.Contains(string(output), "No such file") &&
                !strings.Contains(string(output), "Protocol not supported") &&
                !strings.Contains(string(output), "No such process") {
                fmt.Printf("%s[!] Failed command %d/%d: %s%s\n", bcolors.BrightRed, i+1, totalCommands, cmdStr, bcolors.Endc)
                if string(output) != "" {
                    fmt.Printf("%sOutput: %s%s\n", bcolors.BrightYellow, string(output), bcolors.Endc)
                }
                lastError = err
            }
        } else {
            successCount++
        }

        if i%10 == 0 {
            fmt.Printf("\n%s[+] Configuring iptables rules ... (%d/%d)%s", bcolors.BrightRed, i, totalCommands, bcolors.Endc)
        }
        time.Sleep(30 * time.Millisecond)
    }

    fmt.Printf("\n%s[+] Completed: %d/%d commands executed ...%s\n", bcolors.BrightBlue, successCount, totalCommands, bcolors.Endc)

    if lastError != nil {
        return fmt.Errorf("some iptables commands failed during Tor setup")
    }

    fmt.Printf("\n%s%s[*] %sAll traffic is now forced through tor!", bcolors.Bold, bcolors.Green, bcolors.Endc)
    fmt.Printf("%s%s\n", bcolors.Green, `
    TCP   Redirected through Tor
    DNS   Redirected through Tor
    IPv6  Disabled (no leak path)
    ICMP  Allowed for testing%s`, bcolors.Endc)

    return nil
}

func verifyIptablesRules() error {
    cmd := exec.Command("iptables", "-t", "nat", "-L", "OUTPUT", "-n")
    output, err := cmd.Output()
    if err != nil {
        return fmt.Errorf("Failed to verify NAT rules: %v\n", err)
    }

    if !strings.Contains(string(output), "REDIRECT") {
        return fmt.Errorf("REDIRECT rules not found in iptables")
    }
    if !strings.Contains(string(output), "9040") {
        return fmt.Errorf("Tor TransPort (9040) not found in rules")
    }
    if !strings.Contains(string(output), "5353") {
        return fmt.Errorf("DNS redirect (5353) not found in rules")
    }
    return nil
}

func getNonLoopbackInterfaces() []string {
    var interfaces []string
    files, err := os.ReadDir("/sys/class/net")
    if err != nil {
        return []string{"eth0", "wlan0"}
    }
    for _, file := range files {
        iface := file.Name()
        if iface != "lo" {
            interfaces = append(interfaces, iface)
        }
    }
    return interfaces
}

func saveFirewallRules() error {
    backupFile := "/etc/iptables_rules_original_" + time.Now().Format("2006-01-02_15-04-05") + ".bak"
    cmd := exec.Command("bash", "-c", "sudo iptables-save > "+backupFile)
    if err := cmd.Run(); err != nil {
        return fmt.Errorf("Failed to save iptables rules: %v\n", err)
    }
    fmt.Printf("%s[+] Firewall rules saved to: %s%s\n", bcolors.BrightGreen, backupFile, bcolors.Endc)
    return nil
}

func RestoreIptablesDefault() error {
    commands := []string{
        "iptables -P INPUT ACCEPT",
        "iptables -P FORWARD ACCEPT",
        "iptables -P OUTPUT ACCEPT",
        "iptables -F",
        "iptables -X",
        "iptables -Z",
        "iptables -t nat -F",
        "iptables -t nat -X",
        "iptables -t mangle -F",
        "iptables -t mangle -X",
        "iptables -t raw -F",
        "iptables -t raw -X",
    }

    fmt.Printf("%s[+] Restoring default iptables rules ...%s\n", bcolors.BrightRed, bcolors.Endc)

    var lastError error
    for _, cmdStr := range commands {
        cmd := exec.Command("bash", "-c", "sudo "+cmdStr)
        if err := cmd.Run(); err != nil {
            fmt.Printf("%s[!] Failed: %s%s\n", bcolors.BrightRed, cmdStr, bcolors.Endc)
            lastError = err
        }
        time.Sleep(50 * time.Millisecond)
    }

    if lastError != nil {
        return fmt.Errorf("Failed to restore default rules")
    }

    fmt.Printf("%s[+] Default iptables rules restored%s\n", bcolors.BrightGreen, bcolors.Endc)
    return nil
}

func CheckDefaultRules() (string, string) {
    cmd := exec.Command("bash", "-c", "iptables-save | grep '^\\-' | wc -l")
    output, err := cmd.CombinedOutput()
    if err != nil {
        return "", string(output)
    }
    return string(output), ""
}

func ResetToDefault(overridePass bool, resetAsChildFunc bool) error {
    if !overridePass {
        if err := saveFirewallRules(); err != nil {
            fmt.Printf("%s[!] Could not save rules: %v%s\n", bcolors.BrightYellow, err, bcolors.Endc)
        }

        fmt.Printf("%s\nThis will overwrite all of your existing rules %sY(do it)%s/%sN(exit)%s: ", bcolors.Colors(), bcolors.Green, bcolors.Endc, bcolors.BrightRed, bcolors.Endc)

        var resetConsent string
        fmt.Scanln(&resetConsent)

        if strings.ToLower(resetConsent) == "n" {
            fmt.Printf("%sCopy that..\n%s", bcolors.BrightRed, bcolors.Endc)
            return nil
        } else if strings.ToLower(resetConsent) != "y" {
            return fmt.Errorf("invalid input, aborting reset")
        }
    }

    if err := RestoreIptablesDefault(); err != nil {
        fmt.Printf("%s[!] Failed to restore iptables: %v%s\n", bcolors.BrightRed, err, bcolors.Endc)
        commands := []string{
            "iptables -F", "iptables -X",
            "iptables -t nat -F", "iptables -t nat -X",
            "iptables -t mangle -F", "iptables -t mangle -X",
            "iptables -t raw -F", "iptables -t raw -X",
            "iptables -P INPUT ACCEPT",
            "iptables -P OUTPUT ACCEPT",
            "iptables -P FORWARD ACCEPT",
        }
        for _, cmdStr := range commands {
            cmd := exec.Command("bash", "-c", "sudo "+cmdStr)
            if err := cmd.Run(); err != nil {
                fmt.Printf("%s[!] Failed: %s%s\n", bcolors.BrightRed, cmdStr, bcolors.Endc)
            }
            time.Sleep(50 * time.Millisecond)
        }
    }

    if !resetAsChildFunc {
        fmt.Printf("%s[+] Iptables reset to default ...%s\n", bcolors.BrightGreen, bcolors.Endc)
    }
    return nil
}

func StopServices() error {
    activeInterface := utils.InterFace()
    fmt.Printf("%s[+] Killing: macchanger, dnsmasq, privoxy, squid, tor%s\n", bcolors.BrightBlue, bcolors.Endc)

    services := []string{
        fmt.Sprintf("changemac@%s.service", activeInterface),
        "dnsmasq.service",
        "squid.service",
        "privoxy.service",
        "tor@default.service",
    }

    var stoppedServices []string
    var failedServices []string

    for _, service := range services {
        cmd := exec.Command("systemctl", "stop", service)
        if err := cmd.Run(); err != nil {
            fmt.Printf("%s[!] Failed to stop %s: %v%s\n", bcolors.BrightRed, service, err, bcolors.Endc)
            failedServices = append(failedServices, service)
        } else {
            stoppedServices = append(stoppedServices, service)
        }
        time.Sleep(100 * time.Millisecond)
    }

    if len(stoppedServices) > 0 {
        fmt.Printf("%s%s[+] %sStopped: %s%s%s\n\n", bcolors.Bold, bcolors.BrightGreen, bcolors.Endc, bcolors.Cyan, strings.Join(stoppedServices, " , "), bcolors.Endc)
    }
    if len(failedServices) > 0 {
        fmt.Printf("%s[!] Failed to stop: %s%s\n", bcolors.BrightRed, strings.Join(failedServices, ", "), bcolors.Endc)
        return fmt.Errorf("Failed to stop %d services", len(failedServices))
    }
    return nil
}

func getIPGeolocation(ip string) {
    info, err := getIPInfo(ip)
    if err != nil {
        fmt.Printf("%s[!] Could not retrieve geolocation data%s\n", bcolors.BrightRed, bcolors.Endc)
        return
    }

    now := time.Now()
    startTime := time.Now()
    responseTime := time.Since(startTime).Round(time.Millisecond)

    fmt.Printf(`%s
{
  "ip_address": "%s%s%s",
  "geolocation": {
    "continent": "%s%s%s",
    "country": "%s%s%s",
    "region": "%s%s%s",
    "city": "%s%s%s",
    "coordinates": {
      "latitude": %s%.6f%s,
      "longitude": %s%.6f%s
    },
    "isp": "%s%s%s"
  },
  "service_provider": "%s%s%s",
  "timestamp": {
    "unix": %s%d%s,
    "iso8601": "%s%s%s",
    "human_readable": "%s%s%s",
    "timezone": "%s%s%s"
  },
  "query_info": {
    "success": %strue%s,
    "response_time": "%s%s%s"
  }
}
%s`, bcolors.Endc,
        bcolors.Cyan, info.IP, bcolors.Endc,
        bcolors.Cyan, info.Continent, bcolors.Endc,
        bcolors.Cyan, info.Country, bcolors.Endc,
        bcolors.Cyan, info.Region, bcolors.Endc,
        bcolors.Cyan, info.City, bcolors.Endc,
        bcolors.Cyan, info.Latitude, bcolors.Endc,
        bcolors.Cyan, info.Longitude, bcolors.Endc,
        bcolors.Cyan, info.ISP, bcolors.Endc,
        bcolors.Cyan, info.ISP, bcolors.Endc,
        bcolors.Cyan, now.Unix(), bcolors.Endc,
        bcolors.Cyan, now.Format(time.RFC3339), bcolors.Endc,
        bcolors.Cyan, now.Format("Monday, January 2, 2006 at 3:04:05 PM"), bcolors.Endc,
        bcolors.Cyan, now.Format("MST"), bcolors.Endc,
        bcolors.Cyan, bcolors.Endc,
        bcolors.Cyan, responseTime.String(), bcolors.Endc,
        bcolors.Endc)
}

func getString(data map[string]interface{}, keys ...string) string {
    for _, key := range keys {
        if value, exists := data[key]; exists {
            if str, ok := value.(string); ok {
                return str
            }
        }
    }
    return "Unknown"
}

func getFloat(data map[string]interface{}, keys ...string) float64 {
    for _, key := range keys {
        if value, exists := data[key]; exists {
            switch v := value.(type) {
            case float64:
                return v
            case float32:
                return float64(v)
            case int:
                return float64(v)
            case string:
                if f, err := strconv.ParseFloat(v, 64); err == nil {
                    return f
                }
            }
        }
    }
    return 0.0
}

func isValidIP(ip string) bool {
    return net.ParseIP(ip) != nil && !strings.Contains(ip, "<")
}


func CheckIptables() string {
    cmd := exec.Command("iptables", "-t", "nat", "-L", "-n")
    output, err := cmd.CombinedOutput()
    if err != nil {
        fmt.Printf("%s[!] Error while checking the iptables details ...%s\n", bcolors.BrightRed, bcolors.Endc)
    }
    return string(output)
}

func getIPInfo(ip string) (IPGeoInfo, error) {
    info := IPGeoInfo{IP: ip}
    for _, apiTemplate := range GeoAPIs {
        apiUrl := fmt.Sprintf(apiTemplate, ip)
        resp, err := http.Get(apiUrl)
        if err != nil {
            continue
        }
        defer resp.Body.Close()
        if resp.StatusCode != http.StatusOK {
            continue
        }
        body, err := io.ReadAll(resp.Body)
        if err != nil {
            continue
        }
        var geoData map[string]interface{}
        if err := json.Unmarshal(body, &geoData); err != nil {
            continue
        }
        info.Country = getString(geoData, "country", "country_name", "countryName")
        info.Region = getString(geoData, "region", "regionName", "state_prov")
        info.City = getString(geoData, "city")
        info.ISP = getString(geoData, "isp", "org", "asn", "asn_org")
        info.Latitude = getFloat(geoData, "lat", "latitude")
        info.Longitude = getFloat(geoData, "lon", "longitude", "lng")
        info.Continent = getString(geoData, "continent", "continent_name", "continentName")
        if strings.Contains(info.ISP, "AS") {
            parts := strings.Split(info.ISP, " ")
            if len(parts) > 0 {
                info.ASN = parts[0]
            }
        }
        return info, nil
    }
    return info, fmt.Errorf("could not retrieve geolocation data")
}

func CheckLeakTest() (*DNSLeakTestResult, error) {
    fmt.Printf("%s[+] Testing DNS leaks ...%s\n", bcolors.BrightCyan, bcolors.Endc)

    if err := FixDNSLeaks(); err != nil {
        fmt.Printf("%s[!] Auto-fix failed: %v%s\n", bcolors.BrightYellow, err, bcolors.Endc)
    }

    fmt.Printf("%s[+] Please be patient. Getting results ...%s\n", bcolors.BrightCyan, bcolors.Endc)

    result, err := TestDNSLeak()
    if err != nil {
        return nil, fmt.Errorf("DNS leak test failed: %v\n", err)
    }

    fmt.Printf("%s\n", result)

    cleanJSON := stripColors(result)
    var leakResult DNSLeakTestResult
    if err := json.Unmarshal([]byte(cleanJSON), &leakResult); err != nil {
        return nil, fmt.Errorf("Failed to parse DNS leak results: %v\n", err)
    }

    if leakResult.LeakDetected {
        fmt.Printf("%s[!] DNS LEAK DETECTED! Found %d non-Tor DNS servers!%s\n", bcolors.BrightRed, len(leakResult.DNSServers), bcolors.Endc)
        for _, server := range leakResult.DNSServers {
            if !server.ViaTor {
                fmt.Printf("%s[!] Leaked DNS: %s (ISP: %s, Country: %s)%s\n", bcolors.BrightYellow, server.IP, server.ISP, server.Country, bcolors.Endc)
            }
        }
        fmt.Printf("%s[+] Attempting to fix DNS leaks ...%s\n", bcolors.BrightBlue, bcolors.Endc)
        if err := FixDNSLeaks(); err != nil {
            fmt.Printf("%s[!] Failed to fix DNS leaks: %v%s\n", bcolors.BrightRed, err, bcolors.Endc)
        } else {
            fmt.Printf("%s[+] DNS leaks fixed! Please run the test again %s...\n", bcolors.BrightGreen, bcolors.Endc)
        }
        return &leakResult, fmt.Errorf("DNS leak detected")
    }
    fmt.Printf("%s[+] No DNS leaks detected. All DNS queries are going through Tor.%s\n", bcolors.BrightGreen, bcolors.Endc)
    return &leakResult, nil
}

func TestDNSLeak() (string, error) {
    result := DNSLeakTestResult{
        Timestamp: time.Now().Format(time.RFC3339),
        Status:    "completed",
        TestType:  "comprehensive",
    }

    torResult, err := checkTorUsage()
    if err != nil {
        result.Status = "partial"
        result.TorCheck.IsUsingTor = false
    } else {
        result.TorCheck = torResult
    }

    dnsServers, leakDetected := performDNSLeakTests()
    result.DNSServers = dnsServers
    result.LeakDetected = leakDetected

    return formatDNSLeakResultColored(result), nil
}

func checkTorUsage() (TorResult, error) {
    result := TorResult{}

    cmd := exec.Command("timeout", "10", "torify", "curl", "-s", "https://check.torproject.org/api/ip")
    output, err := cmd.Output()
    if err != nil {
        return result, fmt.Errorf("tor check failed: %v\n", err)
    }

    var torResponse struct {
        IP      string `json:"IP"`
        IsTor   bool   `json:"IsTor"`
        Country string `json:"Country"`
    }

    if err := json.Unmarshal(output, &torResponse); err != nil {
        return result, fmt.Errorf("Failed to parse tor response: %v\n", err)
    }

    result.IsUsingTor = torResponse.IsTor
    result.ExitIP = torResponse.IP
    result.ExitCountry = torResponse.Country
    return result, nil
}

func performDNSLeakTests() ([]DNSServer, bool) {
    var servers []DNSServer
    leakDetected := false

    testMethods := []struct {
        name string
        dns  string
    }{
        {"System DNS", ""},
        {"Google DNS", "8.8.8.8"},
        {"Cloudflare DNS", "1.1.1.1"},
        {"OpenDNS", "208.67.222.222"},
    }

    testDomains := []string{"google.com", "facebook.com", "amazon.com", "microsoft.com"}

    systemDNS, err := getSystemDNSServers()
    if err == nil {
        for _, dnsIP := range systemDNS {
            isTor := isDNSThroughTor(dnsIP)
            server := DNSServer{IP: dnsIP, ViaTor: isTor}
            ipInfo, err := getIPInfo(dnsIP)
            if err == nil {
                server.ISP = ipInfo.ISP
                server.Country = ipInfo.Country
                server.ASN = ipInfo.ASN
            }
            servers = append(servers, server)
            if !isTor {
                leakDetected = true
                fmt.Printf("%s[!] DNS leak detected: %s (ISP: %s)%s\n", bcolors.BrightYellow, dnsIP, server.ISP, bcolors.Endc)
            }
        }
    }

    for _, method := range testMethods {
        if method.dns == "" {
            continue
        }
        for _, domain := range testDomains {
            server, err := testDNSResolution(domain, method.dns)
            if err == nil && server.IP != "" {
                isTor := isTorExitNode(server.IP)
                server.ViaTor = isTor
                if !isTor {
                    leakDetected = true
                    fmt.Printf("%s[!] DNS leak detected via %s: %s%s ...\n", bcolors.BrightYellow, method.name, server.IP, bcolors.Endc)
                }
                exists := false
                for _, s := range servers {
                    if s.IP == server.IP {
                        exists = true
                        break
                    }
                }
                if !exists {
                    servers = append(servers, server)
                }
            }
            time.Sleep(100 * time.Millisecond)
        }
    }

    return servers, leakDetected
}

func isDNSThroughTor(dnsIP string) bool {
    if dnsIP == "127.0.0.1" || dnsIP == "::1" {
        return true
    }
    if isTorExitNode(dnsIP) {
        return true
    }
    cmd := exec.Command("timeout", "5", "dig", "+short", "google.com", "@"+dnsIP, "-p", "5353")
    output, err := cmd.Output()
    if err == nil && len(strings.TrimSpace(string(output))) > 0 {
        return true
    }
    if strings.HasPrefix(dnsIP, "10.192.") {
        return true
    }
    return false
}

func FixDNSLeaks() error {
    fmt.Printf("%s[+] Fixing DNS leaks ...%s\n", bcolors.BrightCyan, bcolors.Endc)

    if err := ConfigDnsmasq(); err != nil {
        return fmt.Errorf("Failed to configure dnsmasq: %v\n", err)
    }

    services := []string{torUnit(), "dnsmasq"}
    for _, service := range services {
        if err := exec.Command("sudo", "systemctl", "restart", service).Run(); err != nil {
            fmt.Printf("%s[!] Failed to restart %s: %v%s\n", bcolors.BrightYellow, service, err, bcolors.Endc)
        }
        time.Sleep(500 * time.Millisecond)
    }

    if err := ConfigureResolv(); err != nil {
        return fmt.Errorf("Failed to configure resolv.conf: %v\n", err)
    }

    cmd := exec.Command("dig", "+short", "google.com", "@127.0.0.1", "-p", "53")
    output, err := cmd.Output()
    if err != nil {
        return fmt.Errorf("DNS through dnsmasq failed: %v\n", err)
    }
    if len(strings.TrimSpace(string(output))) == 0 {
        return fmt.Errorf("DNS through dnsmasq returned empty response")
    }

    fmt.Printf("%s[+] DNS leaks fixed ...%s\n", bcolors.BrightGreen, bcolors.Endc)
    return nil
}

func testDNSResolution(domain, dnsServer string) (DNSServer, error) {
    server := DNSServer{IP: dnsServer}
    cmd := exec.Command("dig", "+short", domain, "@"+dnsServer)
    output, err := cmd.Output()
    if err != nil {
        return server, err
    }
    if strings.TrimSpace(string(output)) == "" {
        return server, fmt.Errorf("no DNS response from %s", dnsServer)
    }
    ipInfo, err := getIPInfo(dnsServer)
    if err == nil {
        server.ISP = ipInfo.ISP
        server.Country = ipInfo.Country
        server.ASN = ipInfo.ASN
    } else {
        server.ISP = "Unknown"
        server.Country = "Unknown"
        server.ASN = "Unknown"
    }
    return server, nil
}

func isTorExitNode(ip string) bool {
    client := &http.Client{Timeout: 5 * time.Second}
    resp, err := client.Get("https://check.torproject.org/torbulkexitlist")
    if err != nil {
        return false
    }
    defer resp.Body.Close()
    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return false
    }
    return strings.Contains(string(body), ip)
}

func testSystemDNS() ([]DNSServer, bool) {
    var servers []DNSServer
    leakDetected := false
    dnsServers, err := getSystemDNSServers()
    if err != nil {
        return servers, true
    }
    for _, dnsIP := range dnsServers {
        server := DNSServer{IP: dnsIP, ViaTor: isTorExitNode(dnsIP)}
        if !server.ViaTor {
            leakDetected = true
            ipInfo, err := getIPInfo(dnsIP)
            if err == nil {
                server.ISP = ipInfo.ISP
                server.Country = ipInfo.Country
                server.ASN = ipInfo.ASN
            } else {
                server.ISP = "Unknown"
                server.Country = "Unknown"
                server.ASN = "Unknown"
            }
        }
        servers = append(servers, server)
    }
    return servers, leakDetected
}

func getSystemDNSServers() ([]string, error) {
    content, err := os.ReadFile("/etc/resolv.conf")
    if err != nil {
        return nil, err
    }
    var servers []string
    for _, line := range strings.Split(string(content), "\n") {
        if strings.HasPrefix(line, "nameserver") {
            parts := strings.Fields(line)
            if len(parts) >= 2 {
                servers = append(servers, parts[1])
            }
        }
    }
    return servers, nil
}

func formatDNSLeakResultColored(result DNSLeakTestResult) string {
    dnsServersStr := "null"
    if result.DNSServers != nil && len(result.DNSServers) > 0 {
        dnsServersStr = formatDNSServersColored(result.DNSServers)
    }
    return fmt.Sprintf(`%s
{
  "timestamp": "%s%s%s",
  "status": "%s%s%s",
  "test_type": "%s%s%s",
  "dns_servers": %s,
  "leak_detected": %s%t%s,
  "tor_check": {
    "is_using_tor": %s%t%s,
    "exit_ip": "%s%s%s"%s
  }
}
%s`, bcolors.Endc, bcolors.Cyan, result.Timestamp, bcolors.Endc, bcolors.Cyan, result.Status, bcolors.Endc, bcolors.Cyan, result.TestType, bcolors.Endc, dnsServersStr, bcolors.Cyan, result.LeakDetected, bcolors.Endc, bcolors.Cyan, result.TorCheck.IsUsingTor, bcolors.Endc, bcolors.Cyan, result.TorCheck.ExitIP, bcolors.Endc, formatTorCheckCountry(result.TorCheck), bcolors.Endc)
}

func formatTorCheckCountry(torCheck TorResult) string {
    if torCheck.ExitCountry != "" {
        return fmt.Sprintf(`,
    "exit_country": "%s%s%s"`, bcolors.Cyan, torCheck.ExitCountry, bcolors.Endc)
    }
    return ""
}

func formatDNSServersColored(servers []DNSServer) string {
    var builder strings.Builder
    builder.WriteString("[\n")
    for i, server := range servers {
        builder.WriteString(fmt.Sprintf(`    {
      "ip": "%s%s%s",
      "isp": "%s%s%s",
      "country": "%s%s%s",
      "asn": "%s%s%s",
      "via_tor": %s%t%s
    }`,
            bcolors.Cyan, server.IP, bcolors.Endc, bcolors.Cyan, server.ISP, bcolors.Endc, bcolors.Cyan, server.Country, bcolors.Endc, bcolors.Cyan, server.ASN, bcolors.Endc, bcolors.Cyan, server.ViaTor, bcolors.Endc))
        if i < len(servers)-1 {
            builder.WriteString(",\n")
        }
    }
    builder.WriteString("\n  ]")
    return builder.String()
}

func stripColors(text string) string {
    re := regexp.MustCompile(`\x1b\[[0-9;]*m`)
    return re.ReplaceAllString(text, "")
}

func TorStatus(retryCount int) {
    fmt.Printf("\n%s%s[+] %sChecking status %sTor network %s...", bcolors.Bold, bcolors.Blue, bcolors.Endc, bcolors.Cyan, bcolors.Endc)

    if retryCount >= 3 {
        fmt.Printf("\n%s[!] Failed to check Tor status in 3 attempts %s...", bcolors.BrightRed, bcolors.Endc)
        if err := testTorConnectivity(); err != nil {
            fmt.Printf("\n%s[!] Diagnosis: %v%s ...\n", bcolors.BrightRed, err, bcolors.Endc)
        }
        return
    }

    if err := testTorConnectivity(); err != nil {
        fmt.Printf("\n%s%s[!] %sConnectivity issue: %s%v%s, retrying ...", bcolors.Bold, bcolors.Red, bcolors.Endc, bcolors.Yellow, err, bcolors.Endc)
        time.Sleep(9 * time.Second)
        TorStatus(retryCount + 1)
        return
    }

    result, err := CheckTorStatus()
    if err != nil {
        fmt.Printf("\n%s%s[!] %sStatus check failed: %s%v%s, retrying ...", bcolors.Bold, bcolors.Red, bcolors.Endc, bcolors.Yellow, err, bcolors.Endc)
        time.Sleep(9 * time.Second)
        TorStatus(retryCount + 1)
        return
    }
    displayTorResult(result)
}

func CheckTorStatus() (map[string]string, error) {

    client := &http.Client{
        Timeout: 15 * time.Second,
        Transport: &http.Transport{
            Proxy: http.ProxyURL(&url.URL{
                Scheme: "http",
                Host:   "127.0.0.1:3128",
            }),
        },
    }

    resp, err := client.Get("https://check.torproject.org/api/ip")
    if err == nil {
        defer resp.Body.Close()
        body, err := io.ReadAll(resp.Body)
        if err == nil {
            var result map[string]interface{}
            if err := json.Unmarshal(body, &result); err == nil {
                if isTor, ok := result["IsTor"].(bool); ok && isTor {
                    return map[string]string{
                        "ip":    result["IP"].(string),
                        "title": "Congratulations. You are using Tor.",
                    }, nil
                }
            }
        }
    }

    return nil, fmt.Errorf("could not verify Tor status")
}

func testTorConnectivity() error {
    fmt.Printf("\n%s%s[+] %sTesting %sTor onion connections %s...", bcolors.Bold, bcolors.Blue, bcolors.Endc, bcolors.Cyan, bcolors.Endc)

    if !isTorRunning() {
        return fmt.Errorf("Tor service is not running")
    }

    conn, err := net.DialTimeout("tcp", "127.0.0.1:9050", 5*time.Second)
    if err != nil {
        return fmt.Errorf("Tor SOCKS proxy not responding: %v\n", err)
    }
    conn.Close()

    cmd := exec.Command("timeout", "5", "dig", "+short", "google.com", "@127.0.0.1", "-p", "5353")
    output, err := cmd.Output()
    if err != nil {
        return fmt.Errorf("DNS through Tor failed: %v\n", err)
    }
    if len(strings.TrimSpace(string(output))) == 0 {
        return fmt.Errorf("DNS through Tor returned empty response")
    }

    return nil
}

func extractIP(body string) string {
    ipRegex := regexp.MustCompile(`IP address[^0-9]*([0-9]+\.[0-9]+\.[0-9]+\.[0-9]+)`)
    if matches := ipRegex.FindStringSubmatch(body); len(matches) > 1 {
        return matches[1]
    }
    fallbackRegex := regexp.MustCompile(`\b(?:[0-9]{1,3}\.){3}[0-9]{1,3}\b`)
    if ip := fallbackRegex.FindString(body); ip != "" {
        return ip
    }
    return "[!] Not detected"
}

func extractTitle(body string) string {
    titleRegex := regexp.MustCompile(`<title[^>]*>([^<]+)</title>`)
    if matches := titleRegex.FindStringSubmatch(body); len(matches) > 1 {
        return strings.TrimSpace(matches[1])
    }
    return "Unknown Status"
}

func displayTorResult(result map[string]string) {
    fmt.Printf("\n%s%s[+] %sYour IP address: %s%s%s ...\n", bcolors.Bold, bcolors.Blue, bcolors.Endc, bcolors.Yellow, result["ip"], bcolors.Endc)

    if strings.Contains(result["title"], "Congratulations") {
        fmt.Printf("%s%s[+] %s%s%s%s ...\n", bcolors.Bold, bcolors.Blue, bcolors.Endc, bcolors.Green, result["title"], bcolors.Endc)
        fmt.Printf("%s%s[*] %sYour connection is %ssecured through Tor%s ...\n", bcolors.Bold, bcolors.Green, bcolors.Endc, bcolors.Cyan, bcolors.Endc)
    } else {
        fmt.Printf("%s%s[!] %s%s%s ...\n", bcolors.Bold, bcolors.Red, bcolors.Cyan, result["title"], bcolors.Endc)
        fmt.Printf("%s%s[!] %sWarning: You are NOT using the Tor network!\n", bcolors.Bold, bcolors.BrightYellow, bcolors.Endc)
        fmt.Printf("%s%s[+] %sFor enhanced privacy, consider using Tor network ...\n", bcolors.Bold, bcolors.BrightBlue, bcolors.Endc)
    }
    fmt.Printf("%s", "\n")
}

func StartServices() error {
    activeInterface := utils.InterFace()
    fmt.Printf("%s[+] Starting macchanger, dnsmasq, privoxy, squid, tor%s\n", bcolors.BrightBlue, bcolors.Endc)

    services := []string{
        fmt.Sprintf("changemac@%s.service", activeInterface),
        "tor@default.service",
        "dnsmasq.service",
        "privoxy.service",
        "squid.service",
    }

    var startedServices []string
    var failedServices []string

    for _, service := range services {
        fmt.Printf("    %s[!] Started: %s%s%s\n", bcolors.Bold, bcolors.Endc, bcolors.Cyan, service, bcolors.Endc)
        cmd := exec.Command("systemctl", "restart", service)
        if err := cmd.Run(); err != nil {
            fmt.Printf("%s[!] Failed to start %s: %v%s\n", bcolors.BrightRed, service, err, bcolors.Endc)
            failedServices = append(failedServices, service)
        } else {
            startedServices = append(startedServices, service)
            time.Sleep(500 * time.Millisecond)
        }
    }

    fmt.Printf("%s[+] Verifying services ...%s\n", bcolors.BrightBlue, bcolors.Endc)
    time.Sleep(1 * time.Second)

    var runningServices []string
    var notRunningServices []string
    for _, service := range startedServices {
        cmd := exec.Command("systemctl", "is-active", service)
        output, err := cmd.Output()
        if err == nil && strings.TrimSpace(string(output)) == "active" {
            runningServices = append(runningServices, service)
        } else {
            notRunningServices = append(notRunningServices, service)
        }
    }

    if len(runningServices) > 0 {
        fmt.Printf("%s[+] Running services: %s%s\n", bcolors.BrightBlue, strings.Join(runningServices, ", "), bcolors.Endc)
    }
    if len(notRunningServices) > 0 {
        fmt.Printf("%s[!] Started but not running: %s%s\n", bcolors.BrightYellow, strings.Join(notRunningServices, ", "), bcolors.Endc)
    }
    if len(failedServices) > 0 {
        fmt.Printf("%s[!] Failed to start: %s%s\n", bcolors.BrightRed, strings.Join(failedServices, ", "), bcolors.Endc)
    }

    if len(failedServices) > 0 {
        return fmt.Errorf("Failed to start %d services: %s", len(failedServices), strings.Join(failedServices, ", "))
    }
    if len(notRunningServices) > 0 {
        return fmt.Errorf("%d services started but not running: %s", len(notRunningServices), strings.Join(notRunningServices, ", "))
    }

    fmt.Printf("%s[+] All services started and running ...%s\n", bcolors.BrightGreen, bcolors.Endc)
    return nil
}

func WaitForDNS() error {
    maxAttempts := 10
    for i := 0; i < maxAttempts; i++ {
        cmd := exec.Command("dig", "+short", "google.com", "@127.0.0.1", "-p", "5353")
        output, err := cmd.Output()
        if err == nil && len(strings.TrimSpace(string(output))) > 0 {
            fmt.Printf("%s[+] DNS is ready after %d attempts%s\n", bcolors.BrightGreen, i+1, bcolors.Endc)
            return nil
        }
        fmt.Printf("%s[+] Waiting for DNS to be ready... (%d/%d)%s\n", bcolors.BrightBlue, i+1, maxAttempts, bcolors.Endc)
        time.Sleep(2 * time.Second)
    }
    return fmt.Errorf("DNS service not ready after %d attempts", maxAttempts)
}

func IsServiceActive(service string) (bool, error) {
    cmd := exec.Command("systemctl", "is-active", service)
    output, err := cmd.Output()
    if err != nil {
        if _, ok := err.(*exec.ExitError); ok {
            return false, nil
        }
        return false, err
    }
    return strings.TrimSpace(string(output)) == "active", nil
}

func restoreSingleConfig(backup ConfigBackup) error {
    backupContent, err := os.ReadFile(backup.BackupPath)
    if err != nil {
        return fmt.Errorf("Failed to read backup: %v\n", err)
    }

    if _, err := os.Stat(backup.OriginalPath); err == nil {
        originalContent, err := os.ReadFile(backup.OriginalPath)
        if err == nil && string(originalContent) == string(backupContent) {
            removeBackupFile(backup.BackupPath)
            return nil
        }
    }

    if err := os.WriteFile(backup.OriginalPath, backupContent, 0644); err != nil {
        if sudoErr := exec.Command("sudo", "cp", backup.BackupPath, backup.OriginalPath).Run(); sudoErr != nil {
            return fmt.Errorf("Failed to restore file: %v\n", err)
        }
    }
    removeBackupFile(backup.BackupPath)
    return nil
}

func removeBackupFile(path string) {
    if _, err := os.Stat(path); err != nil {
        return
    }
    if err := os.Remove(path); err != nil {
        if sudoErr := exec.Command("sudo", "rm", "-f", path).Run(); sudoErr != nil {
            fmt.Printf("%s[!] Could not remove backup %s: %v%s\n", bcolors.BrightYellow, path, err, bcolors.Endc)
        }
    }
}

func removeProxyEnv() error {
    proxyFiles := []string{
        "/etc/profile.d/proxy.sh",
        "/etc/profile.d/proxy.csh",
        "/etc/environment",
    }

    for _, file := range proxyFiles {
        if _, err := os.Stat(file); err == nil {
            content, err := os.ReadFile(file)
            if err == nil {
                var newLines []string
                for _, line := range strings.Split(string(content), "\n") {
                    if !strings.Contains(line, "proxy") && !strings.Contains(line, "PROXY") && !strings.Contains(line, "socks") && !strings.Contains(line, "Socks") {
                        newLines = append(newLines, line)
                    }
                }
                if err := os.WriteFile(file, []byte(strings.Join(newLines, "\n")), 0644); err != nil {
                    return fmt.Errorf("Failed to remove proxy from %s: %v", file, err)
                }
            }
        }
    }
    return nil
}

func restartModifiedServices() error {
    services := []string{"systemd-resolved", "tor", "privoxy", "squid", "dnsmasq", "networking"}

    fmt.Printf("%s[+] Restarting modified services ...%s\n", bcolors.BrightBlue, bcolors.Endc)

    var failed []string
    for _, service := range services {
        if !serviceExists(service + ".service") {
            continue
        }
        if err := exec.Command("systemctl", "restart", service).Run(); err != nil {
            fmt.Printf("%s[!] Failed to restart %s: %v%s\n", bcolors.BrightRed, service, err, bcolors.Endc)
            failed = append(failed, service)
        } else {
            fmt.Printf("%s[+] Restarted %s%s\n", bcolors.BrightGreen, service, bcolors.Endc)
        }
        time.Sleep(100 * time.Millisecond)
    }

    if len(failed) > 0 {
        return fmt.Errorf("Failed to restart: %s", strings.Join(failed, ", "))
    }
    return nil
}

func CheckConfigStatus() error {
    configs := map[string]string{
        "/etc/resolv.conf":      "DNS Configuration",
        "/etc/tor/torrc":        "Tor Configuration",
        "/etc/privoxy/config":   "Privoxy Configuration",
        "/etc/squid/squid.conf": "Squid Configuration",
        "/etc/dnsmasq.conf":     "Dnsmasq Configuration",
    }

    fmt.Printf("%s[+] Checking configuration status ...%s\n", bcolors.BrightBlue, bcolors.Endc)

    for path, name := range configs {
        if _, err := os.Stat(path); err == nil {
            content, err := os.ReadFile(path)
            if err == nil {
                isAfricana := strings.Contains(string(content), "africana-framework")
                isTorsocks := strings.Contains(string(content), "torsocks")

                status := "Default"
                color := bcolors.Green
                if isAfricana || isTorsocks {
                    status = "Modified by Tor"
                    color = bcolors.Yellow
                }

                fmt.Printf("  %s•%s %-25s : %s%s%s\n", bcolors.Cyan, bcolors.Endc, name, color, status, bcolors.Endc)
            }
        } else {
            fmt.Printf("  %s•%s %-25s : %s[NOT FOUND]%s\n", bcolors.Cyan, bcolors.Endc, name, bcolors.Red, bcolors.Endc)
        }
    }

    cmd := exec.Command("iptables", "-L", "-n")
    output, err := cmd.Output()
    if err == nil {
        isTorRedirect := strings.Contains(string(output), "REDIRECT") && strings.Contains(string(output), "9040")
        if isTorRedirect {
            fmt.Printf("  %s•%s %-25s : %s%s%s\n", bcolors.Cyan, bcolors.Endc, "Firewall Rules", bcolors.Yellow, "Modified for Tor", bcolors.Endc)
        } else {
            fmt.Printf("  %s•%s %-25s : %s%s%s\n", bcolors.Cyan, bcolors.Endc, "Firewall Rules", bcolors.Green, "Default", bcolors.Endc)
        }
    }

    fmt.Printf("\n")
    return nil
}

func KillTor() error {
    defer StopServices()

    trigger := 0
    fmt.Printf("%s[+] Reverting to default configurations ...%s\n", bcolors.BrightWhite, bcolors.Endc)

    exec.Command("sudo", "chattr", "-i", "/etc/resolv.conf").Run()

    if err := RestoreOriginalConfigs(); err != nil {
        fmt.Printf("%s[!] Some configurations could not be restored: %v%s\n", bcolors.BrightYellow, err, bcolors.Endc)
    }

    exec.Command("bash", "-c", "sudo sysctl -w net.ipv6.conf.all.disable_ipv6=0; "+
        "sudo sysctl -w net.ipv6.conf.default.disable_ipv6=0; "+
        "sudo rm -f /etc/sysctl.d/99-africana-disable-ipv6.conf").Run()

    trigger++
    fmt.Printf("%s[+] Restoring Default Iptables rules ...%s\n", bcolors.BrightRed, bcolors.Endc)

    if _, err := os.Stat("/etc/iptables_rules_torsocks.bak"); err == nil {
        cmd := exec.Command("bash", "-c", "sudo iptables-restore < /etc/iptables_rules_torsocks.bak")
        if output, err := cmd.CombinedOutput(); err != nil {
            fmt.Printf("%s[!] Failed to restore iptables from backup: %v%s\n", bcolors.BrightRed, err, bcolors.Endc)
            fmt.Printf("%s[!] Output: %s%s\n", bcolors.BrightYellow, string(output), bcolors.Endc)
            fmt.Printf("%s[!] Falling back to default reset ...%s\n", bcolors.BrightYellow, bcolors.Endc)
            if err := ResetToDefault(true, true); err != nil {
                return fmt.Errorf("Failed to reset to default: %v\n", err)
            }
        } else {
            fmt.Printf("%s[+] Done restoring from backup ...%s\n", bcolors.BrightGreen, bcolors.Endc)
            os.Remove("/etc/iptables_rules_torsocks.bak")
        }
    } else {
        fmt.Printf("%s[!] No backup found, resetting to default rules ...%s\n", bcolors.BrightYellow, bcolors.Endc)
        if err := ResetToDefault(true, true); err != nil {
            return fmt.Errorf("Failed to reset to default: %v\n", err)
        }
    }
    time.Sleep(1 * time.Second)

    if trigger == 0 {
        return fmt.Errorf("no instances of torsocks have been executed")
    }
    fmt.Printf("%s[+] Everything completed ...%s\n", bcolors.BrightGreen, bcolors.Endc)

    fmt.Printf("%s[+] Preparing to stop all services ...%s\n", bcolors.BrightBlue, bcolors.Endc)
    return nil
}

func RestoreOriginalConfigs() error {
    var restoredFiles []string
    var failedFiles []string

    backups := []ConfigBackup{
        {OriginalPath: "/etc/resolv.conf", BackupPath: "/etc/resolv.conf.bak_afr", ServiceName: "systemd-resolved", RestartCmd: "systemctl restart systemd-resolved"},
        {OriginalPath: "/etc/tor/torrc", BackupPath: "/etc/tor/torrc.bak_afr", ServiceName: "tor", RestartCmd: "systemctl restart tor"},
        {OriginalPath: "/etc/privoxy/config", BackupPath: "/etc/privoxy/config.bak_afr", ServiceName: "privoxy", RestartCmd: "systemctl restart privoxy"},
        {OriginalPath: "/etc/squid/squid.conf", BackupPath: "/etc/squid/squid.conf.bak_afr", ServiceName: "squid", RestartCmd: "systemctl restart squid"},
        {OriginalPath: "/etc/dnsmasq.conf", BackupPath: "/etc/dnsmasq.conf.bak_afr", ServiceName: "dnsmasq", RestartCmd: "systemctl restart dnsmasq"},
        {OriginalPath: "/etc/dhcp/dhclient.conf", BackupPath: "/etc/dhcp/dhclient.conf.bak_afr", ServiceName: "dhclient", RestartCmd: "systemctl restart networking"},
    }

    for _, backup := range backups {
        fmt.Printf("%s[+] Restoring %s...%s\n", bcolors.BrightWhite, filepath.Base(backup.OriginalPath), bcolors.Endc)
        if err := restoreSingleConfig(backup); err != nil {
            fmt.Printf("%s[!] Failed: %v%s\n", bcolors.BrightRed, err, bcolors.Endc)
            failedFiles = append(failedFiles, filepath.Base(backup.OriginalPath))
        } else {
            fmt.Printf("%s[+] Restored %s completed ...%s\n", bcolors.BrightGreen, filepath.Base(backup.OriginalPath), bcolors.Endc)
            restoredFiles = append(restoredFiles, filepath.Base(backup.OriginalPath))
        }
        time.Sleep(200 * time.Millisecond)
    }

    if err := removeProxyEnv(); err != nil {
        fmt.Printf("%s[!] Failed to remove proxy env: %v%s\n", bcolors.BrightYellow, err, bcolors.Endc)
    }
    if err := restartModifiedServices(); err != nil {
        fmt.Printf("%s[!] Failed to restart services: %v%s\n", bcolors.BrightYellow, err, bcolors.Endc)
    }

    fmt.Printf(`
  %s Restored%s : %s%d%s files
  %s Failed%s   : %s%d%s files

`, bcolors.Green, bcolors.Endc, bcolors.Cyan, len(restoredFiles), bcolors.Endc,
        bcolors.Red, bcolors.Endc, bcolors.Cyan, len(failedFiles), bcolors.Endc)

    if len(failedFiles) > 0 {
        return fmt.Errorf("Failed to restore %d files", len(failedFiles))
    }
    fmt.Printf("%s[+] Original configurations restored ...%s\n", bcolors.BrightGreen, bcolors.Endc)
    return nil
}

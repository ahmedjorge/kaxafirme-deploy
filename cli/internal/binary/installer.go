package binary

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"kaxafirme/kxf/internal/sign"
)

//go:embed native/messages.go
var messageSource string

//go:embed native/runtime.go
var runtimeSource string

const installerMain = `
//go:embed payload
var payload []byte
//go:embed service-host
var servicePayload []byte
//go:embed spec.json
var specification []byte
func main() {
 var s Spec
 if e:=json.Unmarshal(specification,&s);e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}
 mode:="";reinstall:=false;uninstall:=false
 for i:=1;i<len(os.Args);i++{switch os.Args[i]{
 case "--mode":i++;if i>=len(os.Args){fmt.Fprintln(os.Stderr,"--mode application|service|both");os.Exit(2)};mode=os.Args[i]
 case "--reinstall":reinstall=true
 case "--uninstall":uninstall=true
 case "--help","-h":fmt.Println("--mode application|service|both --reinstall --uninstall\nPT: Instalar como aplicação, serviço ou ambos. EN: Install as application, service or both.");return
 default:fmt.Fprintln(os.Stderr,Text("unknown option:"),os.Args[i]);os.Exit(2)
 }}
 if s.Flexible&&mode==""&&!uninstall {
  fmt.Println("Modo / Mode: application | service | both ["+s.Mode+"]:")
  var answer string;fmt.Scanln(&answer);if answer!=""{mode=answer}
 }
 s.ServiceHost=servicePayload
 var e error
 if uninstall{e=Uninstall(s)}else{e=Install(s,payload,reinstall,mode)}
 if e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}
 fmt.Println("Concluído / Complete")
}
`

func installer(dir string, c Config, v string, j job, env func(string) string, out, stderr io.Writer) error {
	dist := filepath.Join(dir, "dist", v)
	tmp, e := os.MkdirTemp("", "kxf-installer-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(tmp)
	payload, e := os.ReadFile(filepath.Join(dist, artifact(c, j.Name, v, j.Platform)))
	if e != nil {
		return e
	}
	s := specification(c, v, j.Name)
	var host []byte
	if s.Mode != "application" || s.Flexible {
		host, e = serviceHost(j.Platform, c, env, out, stderr)
		if e != nil {
			return e
		}
	}
	spec, e := json.Marshal(s)
	if e != nil {
		return e
	}
	source := strings.Replace(runtimeSource, "package native", "package main", 1)
	source = strings.Replace(source, "import (", "import (\n _ \"embed\"", 1) + strings.TrimPrefix(messageSource, "package native\n") + installerMain
	for n, b := range map[string][]byte{"go.mod": []byte("module kxf-installer\n\ngo 1.22\n"), "main.go": []byte(source), "payload": payload, "service-host": host, "spec.json": spec} {
		if e = os.WriteFile(filepath.Join(tmp, n), b, 0600); e != nil {
			return e
		}
	}
	name := installerName(c, j.Name, v, j.Platform)
	path := filepath.Join(tmp, name)
	if e = command(tmp, []string{"GOOS=" + j.Platform.OS, "GOARCH=" + j.Platform.Arch, "CGO_ENABLED=0", "GOWORK=off"}, out, stderr, "go", "build", "-trimpath", "-o", path, "."); e != nil {
		return e
	}
	if e = sign.Artifact(path, c.Bin.Product, j.Platform.OS, env, out, stderr); e != nil {
		return e
	}
	for _, suffix := range []string{"", ".sig"} {
		data, e := os.ReadFile(path + suffix)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return e
		}
		if e = os.WriteFile(filepath.Join(dist, name)+suffix, data, 0755); e != nil {
			return e
		}
	}
	sum, e := digest(filepath.Join(dist, name))
	if e != nil {
		return e
	}
	data, e := json.MarshalIndent(receipt{c.Project, j.Name, v, j.Platform.String(), sum}, "", "  ")
	if e != nil {
		return e
	}
	if e = os.WriteFile(filepath.Join(dist, name)+".kxf.json", data, 0644); e != nil {
		return e
	}
	fmt.Fprintln(out, filepath.Join(dist, name))
	return nil
}

func installerName(c Config, n, v string, p Platform) string {
	name := c.Project + "-" + n + "-" + v + "-" + p.String() + "-installer"
	if p.OS == "windows" {
		name += ".exe"
	}
	return name
}

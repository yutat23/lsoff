package listen

import (
	"strings"
	"time"
)

// Keep process ages and identities consistent across refreshes.
var demoStart = time.Now()

func List() ([]Entry, error) {
	entries := []Entry{{
		Source: SourceDocker, Name: "docker:grafana", Addr: "0.0.0.0", Port: 3002,
		ContainerID: "57e9a46af18d", ContainerProtocol: "tcp", ContainerPort: 3000,
	}}
	add := func(proto Proto, port uint16, pid int, project, name, cmd, addresses string, minutes int) {
		for _, addr := range strings.Fields(addresses) {
			entries = append(entries, Entry{
				Proto: proto, Addr: addr, Port: port, PID: pid, Start: ^uint64(0),
				Name: name, Path: "/usr/local/bin/" + name, Project: project,
				Cwd: "/work/" + project, Cmdline: cmd,
				StartTime: demoStart.Add(-time.Duration(minutes) * time.Minute),
			})
		}
	}
	const vite = "node --inspect ./node_modules/vite/bin/vite.js --port 5173"
	add(TCP, 4000, 18274, "store-api", "python", "python -m uvicorn app:api --host 0.0.0.0 --port 4000", "0.0.0.0", 86)
	add(TCP, 5173, 42108, "storefront", "node", vite, "127.0.0.1 ::1", 12)
	add(TCP, 5174, 42516, "admin", "node", "node ./node_modules/vite/bin/vite.js --host --port 5174", "0.0.0.0", 8)
	add(UDP, 5353, 1097, "local-dns", "dnsmasq", "dnsmasq --port=5353", "127.0.0.1", 249)
	add(TCP, 5432, 9814, "data", "postgres", "postgres -D ./data", "127.0.0.1 ::1", 152)
	add(TCP, 6006, 42850, "ui-kit", "node", "node ./node_modules/storybook/bin/index.js dev", "127.0.0.1", 19)
	add(TCP, 6379, 8621, "cache", "redis-server", "redis-server 127.0.0.1:6379", "127.0.0.1", 170)
	add(TCP, 8080, 39012, "gateway", "node", "node server.js --port 8080", "0.0.0.0", 57)
	add(UDP, 8125, 12514, "metrics", "statsd", "statsd ./config.js", "0.0.0.0", 100)
	add(TCP, 8443, 26443, "proxy", "nginx", "nginx -c ./nginx.conf", "0.0.0.0", 66)
	add(TCP, 9229, 42108, "storefront", "node", vite, "127.0.0.1", 12)
	Sort(entries)
	return entries, nil
}

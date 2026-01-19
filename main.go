package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"sync/atomic"
	"time"
)

type Server struct {
	Addr        string
	Weight      int
	Connections int64
}

type ServerPool struct {
	servers sync.Map
}

func (sp *ServerPool) AddServer(addr string, weight int) {
	sp.servers.Store(addr, &Server{Addr: addr, Weight: weight})
}

func (sp *ServerPool) RemoveServer(addr string) {
	sp.servers.Delete(addr)
}

func (sp *ServerPool) GetServers() []*Server {
	servers := make([]*Server, 0)
	sp.servers.Range(func(_, value interface{}) bool {
		servers = append(servers, value.(*Server))
		return true
	})
	return servers
}

func LeastConnections(servers []*Server) *Server {
	var candidates []*Server
	leastConns := int64(1<<63 - 1)

	for _, server := range servers {
		if server.Connections < leastConns {
			candidates = []*Server{server}
			leastConns = server.Connections
		} else if server.Connections == leastConns {
			candidates = append(candidates, server)
		}
	}

	if len(candidates) == 0 {
		return nil
	}

	// Return random server from candidates with equal connections
	return candidates[rand.Intn(len(candidates))]
}

func healthCheck(server *Server) bool {
	url, err := url.Parse("http://" + server.Addr)
	if err != nil {
		return false
	}

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	resp, err := client.Get(url.String())
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func runHealthCheck(sp *ServerPool, interval time.Duration) {
	for {
		time.Sleep(interval)
		sp.servers.Range(func(addr, server interface{}) bool {
			healthy := healthCheck(server.(*Server))
			if !healthy {
				sp.RemoveServer(addr.(string))
			}
			return true
		})
	}
}

type LoadBalancer struct {
	serverPool *ServerPool
	algorithm  func(servers []*Server) *Server
	interval   time.Duration
}

func (lb *LoadBalancer) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	servers := lb.serverPool.GetServers()
	if len(servers) == 0 {
		http.Error(w, "There are no servers available", http.StatusServiceUnavailable)
		return
	}

	server := lb.algorithm(servers)
	if server == nil {
		http.Error(w, "There are no servers available", http.StatusServiceUnavailable)
		return
	}

	atomic.AddInt64(&server.Connections, 1)
	defer atomic.AddInt64(&server.Connections, -1)

	proxy := httputil.NewSingleHostReverseProxy(&url.URL{
		Scheme: "http",
		Host:   server.Addr,
	})

	proxy.ServeHTTP(w, req)
}

func main() {
	serverPool := &ServerPool{}
	algorithm := LeastConnections
	interval := 5 * time.Second

	serverPool.AddServer("127.0.0.1:8081", 1)
	serverPool.AddServer("127.0.0.1:8082", 2)
	serverPool.AddServer("127.0.0.1:8083", 3)

	lb := &LoadBalancer{
		serverPool: serverPool,
		algorithm:  algorithm,
		interval:   interval,
	}

	go runHealthCheck(serverPool, interval)

	http.Handle("/", lb)
	fmt.Println("starting load balancer server at port 8080 ...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

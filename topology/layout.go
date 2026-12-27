// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package topology

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// BuildHostTopologyTree builds and lays out the 4-level collapsible Remote Host
// Topology tree (Host -> NIC -> Gateway/Hop/Listener -> Remote Peer) with
// collision-free monotonic per-column Y tracking.
func BuildHostTopologyTree(snap HostSnapshot, opts TreeFilterOptions) TreeGraph {
	graph := TreeGraph{
		NICCount:      len(snap.NICs),
		ActiveConnCnt: len(snap.Connections),
		ListenerCount: len(snap.Listeners),
	}

	protoSet := map[string]bool{}
	for _, c := range snap.Connections {
		graph.CountAll++
		if c.Direction == DirInbound {
			graph.CountInbound++
		} else {
			graph.CountOutbound++
		}
		if c.L7Proto != "" {
			protoSet[c.L7Proto] = true
		}
	}
	for _, l := range snap.Listeners {
		graph.CountAll++
		graph.CountListening++
		if l.L7Proto != "" {
			protoSet[l.L7Proto] = true
		}
	}
	for p := range protoSet {
		graph.Protocols = append(graph.Protocols, p)
	}
	sort.Strings(graph.Protocols)

	dirFilter := strings.ToLower(strings.TrimSpace(opts.Direction))
	if dirFilter == "" {
		dirFilter = "all"
	}
	protoFilter := strings.ToLower(strings.TrimSpace(opts.Protocol))
	if protoFilter == "" {
		protoFilter = "all"
	}
	query := strings.ToLower(strings.TrimSpace(opts.SearchQuery))

	matchesConn := func(c SocketConn) bool {
		if opts.FocusListenOnly {
			return false
		}
		if opts.FocusNIC != "" && c.OutNIC != opts.FocusNIC {
			return false
		}
		if opts.FocusRemoteIP != "" && c.RemoteIP != opts.FocusRemoteIP {
			return false
		}
		if dirFilter == "listening" {
			return false
		}
		if dirFilter == "outbound" && c.Direction != DirOutbound {
			return false
		}
		if dirFilter == "inbound" && c.Direction != DirInbound {
			return false
		}
		if protoFilter != "all" && !strings.EqualFold(c.L7Proto, protoFilter) && !strings.EqualFold(c.Proto, protoFilter) {
			return false
		}
		if query != "" {
			hay := strings.ToLower(fmt.Sprintf("%s %s %s %s %d %d %s %s %s",
				c.OutNIC, c.GatewayIP, c.RemoteIP, c.RouteCIDR, c.LocalPort, c.RemotePort, c.Process, c.L7Proto, c.PeerHint))
			if !strings.Contains(hay, query) {
				return false
			}
		}
		return true
	}

	matchesListener := func(l SocketListener) bool {
		if opts.FocusRemoteIP != "" {
			return false
		}
		if opts.FocusNIC != "" && l.NIC != opts.FocusNIC {
			return false
		}
		if dirFilter == "outbound" || dirFilter == "inbound" {
			return false
		}
		if protoFilter != "all" && !strings.EqualFold(l.L7Proto, protoFilter) && !strings.EqualFold(l.Proto, protoFilter) {
			return false
		}
		if query != "" {
			hay := strings.ToLower(fmt.Sprintf("%s %s %d %s %s listen", l.NIC, l.BindIP, l.Port, l.Process, l.L7Proto))
			if !strings.Contains(hay, query) {
				return false
			}
		}
		return true
	}

	connsByNIC := map[string][]SocketConn{}
	for _, c := range snap.Connections {
		if matchesConn(c) {
			connsByNIC[c.OutNIC] = append(connsByNIC[c.OutNIC], c)
		}
	}
	listByNIC := map[string][]SocketListener{}
	allListByNIC := map[string][]SocketListener{}
	for _, l := range snap.Listeners {
		if opts.FocusNIC == "" || l.NIC == opts.FocusNIC {
			allListByNIC[l.NIC] = append(allListByNIC[l.NIC], l)
		}
		if matchesListener(l) {
			listByNIC[l.NIC] = append(listByNIC[l.NIC], l)
		}
	}

	gwSet := map[string]bool{}
	for _, c := range snap.Connections {
		key := c.OutNIC + "|" + string(c.HopKind) + "|" + firstNonEmpty(c.GatewayIP, c.RouteCIDR)
		gwSet[key] = true
	}
	graph.GatewayCount = len(gwSet)

	// Level 0: Root Host Node
	hostID := "host:root"
	hostCollapsed := opts.Collapsed[hostID]
	hostSub := firstNonEmpty(snap.HostAddr, snap.Hostname)
	if snap.Username != "" {
		hostSub = fmt.Sprintf("%s@%s", snap.Username, hostSub)
	}
	hostMeta := fmt.Sprintf("%d NICs", len(snap.NICs))
	if snap.OSFamily != "" {
		hostMeta = fmt.Sprintf("%s · %d NICs", strings.ToUpper(snap.OSFamily), len(snap.NICs))
	}
	hostNode := &TreeNode{
		ID:          hostID,
		Level:       0,
		Kind:        NodeKindHost,
		Title:       firstNonEmpty(snap.Hostname, "remote-host"),
		Subtitle:    hostSub,
		MetaLine:    hostMeta,
		Badge:       "HOST",
		AccentKind:  "host",
		Collapsible: len(snap.NICs) > 0,
		Collapsed:   hostCollapsed,
		W:           224,
		H:           84,
	}

	childrenOf := map[string][]*TreeNode{}
	allNodes := []*TreeNode{hostNode}
	var edges []TreeEdge

	visibleNICs := make([]NICInfo, 0, len(snap.NICs))
	for _, nic := range snap.NICs {
		if opts.FocusNIC != "" && nic.Name != opts.FocusNIC {
			continue
		}
		if query != "" || dirFilter != "all" || protoFilter != "all" || opts.FocusListenOnly || opts.FocusRemoteIP != "" {
			nicMatch := query != "" && strings.Contains(strings.ToLower(nic.Name+" "+nic.PrimaryCIDR()), query)
			if !nicMatch && len(connsByNIC[nic.Name]) == 0 && len(listByNIC[nic.Name]) == 0 {
				continue
			}
		}
		visibleNICs = append(visibleNICs, nic)
	}

	// On high-density hosts (>8 NICs), group completely idle non-primary NICs into a collapsible group node.
	var idleNICs []NICInfo
	if !hostCollapsed && len(visibleNICs) > 8 && opts.FocusNIC == "" && query == "" {
		activeNICs := make([]NICInfo, 0, len(visibleNICs))
		for _, nic := range visibleNICs {
			hasTraffic := len(connsByNIC[nic.Name]) > 0 || len(listByNIC[nic.Name]) > 0
			if !hasTraffic && nic.Type != NICTypeWAN && nic.Type != NICTypeLAN {
				idleNICs = append(idleNICs, nic)
				continue
			}
			activeNICs = append(activeNICs, nic)
		}
		if len(idleNICs) >= 3 {
			visibleNICs = activeNICs
		} else {
			idleNICs = nil
		}
	}

	if hostCollapsed {
		hostNode.HiddenChildren = len(visibleNICs) + len(idleNICs)
	} else {
		for idx := range visibleNICs {
			nic := visibleNICs[idx]
			nicCopy := nic
			nicID := "nic:" + nic.Name
			nicConns := connsByNIC[nic.Name]
			nicLists := listByNIC[nic.Name]

			listenKey := func(proto string, port int) string {
				return fmt.Sprintf("%s|%d", proto, port)
			}
			nicListenerByKey := map[string]SocketListener{}
			nicListenerOrder := []string{}
			for _, ls := range allListByNIC[nic.Name] {
				lk := listenKey(ls.Proto, ls.Port)
				if _, exists := nicListenerByKey[lk]; !exists {
					nicListenerByKey[lk] = ls
					nicListenerOrder = append(nicListenerOrder, lk)
				}
			}

			inboundByListener := map[string][]SocketConn{}
			var hopConns []SocketConn
			for _, c := range nicConns {
				if c.Direction == DirInbound {
					lk := listenKey(c.Proto, c.LocalPort)
					if _, hasListener := nicListenerByKey[lk]; hasListener {
						inboundByListener[lk] = append(inboundByListener[lk], c)
						continue
					}
				}
				hopConns = append(hopConns, c)
			}

			var activeListeners []SocketListener
			activeListenerKeys := map[string]bool{}
			if !opts.FocusListenOnly && dirFilter != "listening" {
				for _, lk := range nicListenerOrder {
					if len(inboundByListener[lk]) > 0 {
						activeListeners = append(activeListeners, nicListenerByKey[lk])
						activeListenerKeys[lk] = true
					}
				}
			}
			var idleListeners []SocketListener
			for _, ls := range nicLists {
				if activeListenerKeys[listenKey(ls.Proto, ls.Port)] {
					continue
				}
				idleListeners = append(idleListeners, ls)
			}

			type hopBucket struct {
				key       string
				kind      HopKind
				gwIP      string
				gwMAC     string
				routeCIDR string
				routeRaw  string
				metric    int
				conns     []SocketConn
			}
			bucketOrder := []string{}
			buckets := map[string]*hopBucket{}
			for _, c := range hopConns {
				hk := string(c.HopKind) + "|" + firstNonEmpty(c.GatewayIP, c.RouteCIDR)
				b, ok := buckets[hk]
				if !ok {
					b = &hopBucket{
						key:       hk,
						kind:      c.HopKind,
						gwIP:      c.GatewayIP,
						gwMAC:     c.GatewayMAC,
						routeCIDR: c.RouteCIDR,
						routeRaw:  c.RouteRaw,
						metric:    c.RouteMetric,
					}
					buckets[hk] = b
					bucketOrder = append(bucketOrder, hk)
				}
				b.conns = append(b.conns, c)
			}

			childCount := len(bucketOrder) + len(activeListeners) + len(idleListeners)
			nicCollapsed := opts.Collapsed[nicID]
			nicNode := &TreeNode{
				ID:          nicID,
				ParentID:    hostID,
				Level:       1,
				Kind:        NodeKindNIC,
				Title:       nic.Name,
				Subtitle:    firstNonEmpty(nic.PrimaryCIDR(), nic.MAC),
				MetaLine:    FormatRateCompact(nic.RxRateBps, nic.TxRateBps),
				Badge:       strings.ToUpper(string(nic.Type)),
				AccentKind:  string(nic.Type),
				Collapsible: childCount > 0,
				Collapsed:   nicCollapsed,
				NICName:     nic.Name,
				NICRef:      &nicCopy,
				Conns:       nicConns,
				W:           202,
				H:           68,
			}
			allNodes = append(allNodes, nicNode)
			childrenOf[hostID] = append(childrenOf[hostID], nicNode)
			edges = append(edges, TreeEdge{
				ID:     hostID + "->" + nicID,
				FromID: hostID,
				ToID:   nicID,
				Accent: string(nic.Type),
			})

			if nicCollapsed {
				nicNode.HiddenChildren = childCount
				continue
			}

			// Level-2 Hop/Gateway nodes
			for _, hk := range bucketOrder {
				b := buckets[hk]
				hopID := fmt.Sprintf("hop:%s:%s", nic.Name, hk)
				hopTitle, hopSub, hopBadge, hopAccent := formatHopPresentation(b.kind, b.gwIP, b.routeCIDR, b.metric)

				peerOrder := []string{}
				peerConns := map[string][]SocketConn{}
				for _, c := range b.conns {
					if _, ok := peerConns[c.RemoteIP]; !ok {
						peerOrder = append(peerOrder, c.RemoteIP)
					}
					peerConns[c.RemoteIP] = append(peerConns[c.RemoteIP], c)
				}

				hopCollapsed := opts.Collapsed[hopID]
				hopNode := &TreeNode{
					ID:          hopID,
					ParentID:    nicID,
					Level:       2,
					Kind:        NodeKindGateway,
					Title:       hopTitle,
					Subtitle:    hopSub,
					MetaLine:    b.gwMAC,
					Badge:       hopBadge,
					AccentKind:  hopAccent,
					Collapsible: len(peerOrder) > 0,
					Collapsed:   hopCollapsed,
					NICName:     nic.Name,
					GatewayIP:   b.gwIP,
					GatewayMAC:  b.gwMAC,
					RouteCIDR:   b.routeCIDR,
					RouteRaw:    b.routeRaw,
					HopKind:     b.kind,
					NICRef:      &nicCopy,
					Conns:       b.conns,
					W:           204,
					H:           64,
				}
				allNodes = append(allNodes, hopNode)
				childrenOf[nicID] = append(childrenOf[nicID], hopNode)
				edges = append(edges, TreeEdge{
					ID:     nicID + "->" + hopID,
					FromID: nicID,
					ToID:   hopID,
					Accent: hopAccent,
				})

				if hopCollapsed {
					hopNode.HiddenChildren = len(peerOrder)
					continue
				}

				// Level-3 Remote Peer IP nodes
				for _, peerIP := range peerOrder {
					pConns := peerConns[peerIP]
					first := pConns[0]
					peerID := fmt.Sprintf("peer:%s:%s", hopID, peerIP)
					svcPort := first.RemotePort
					if first.Direction == DirInbound {
						svcPort = first.LocalPort
					}
					edgeLbl := fmt.Sprintf("%s :%d", first.L7Proto, svcPort)
					if len(pConns) > 1 {
						edgeLbl = fmt.Sprintf("%s +%d", edgeLbl, len(pConns)-1)
					}
					peerSub := firstNonEmpty(first.PeerHint, first.Process)
					if first.PID > 0 && first.Process != "" {
						peerSub = fmt.Sprintf("%s [PID %d]", first.Process, first.PID)
					}
					accent := "outbound"
					if first.Direction == DirInbound {
						accent = "inbound"
					}
					peerNode := &TreeNode{
						ID:         peerID,
						ParentID:   hopID,
						Level:      3,
						Kind:       NodeKindPeer,
						Title:      peerIP,
						Subtitle:   peerSub,
						MetaLine:   fmt.Sprintf("%s :%d -> :%d", strings.ToUpper(first.Proto), first.LocalPort, first.RemotePort),
						Badge:      first.L7Proto,
						AccentKind: accent,
						NICName:    nic.Name,
						GatewayIP:  b.gwIP,
						GatewayMAC: b.gwMAC,
						RouteCIDR:  b.routeCIDR,
						RouteRaw:   b.routeRaw,
						HopKind:    b.kind,
						PeerIP:     peerIP,
						Direction:  first.Direction,
						Proto:      first.Proto,
						Port:       svcPort,
						PID:        first.PID,
						Process:    first.Process,
						L7Proto:    first.L7Proto,
						NICRef:     &nicCopy,
						Conns:      pConns,
						W:          204,
						H:          60,
					}
					allNodes = append(allNodes, peerNode)
					childrenOf[hopID] = append(childrenOf[hopID], peerNode)
					edges = append(edges, TreeEdge{
						ID:        hopID + "->" + peerID,
						FromID:    hopID,
						ToID:      peerID,
						Label:     AbbreviateEdgeLabel(edgeLbl),
						Direction: first.Direction,
						Accent:    accent,
					})
				}
			}

			// Level-2 Active Listening Socket nodes with Level-3 Inbound Client Peers
			for ai := range activeListeners {
				ls := activeListeners[ai]
				lsCopy := ls
				lk := listenKey(ls.Proto, ls.Port)
				inConns := inboundByListener[lk]
				peerOrder := []string{}
				peerConns := map[string][]SocketConn{}
				for _, c := range inConns {
					if _, ok := peerConns[c.RemoteIP]; !ok {
						peerOrder = append(peerOrder, c.RemoteIP)
					}
					peerConns[c.RemoteIP] = append(peerConns[c.RemoteIP], c)
				}
				lid := fmt.Sprintf("listen:%s:%s:%d", nic.Name, ls.Proto, ls.Port)
				lCollapsed := opts.Collapsed[lid]
				procSub := ls.Process
				if ls.PID > 0 && ls.Process != "" {
					procSub = fmt.Sprintf("%s · PID %d", ls.Process, ls.PID)
				}
				listenNode := &TreeNode{
					ID:          lid,
					ParentID:    nicID,
					Level:       2,
					Kind:        NodeKindListener,
					Title:       fmt.Sprintf("LISTEN :%d", ls.Port),
					Subtitle:    firstNonEmpty(procSub, ls.BindIP),
					MetaLine:    fmt.Sprintf("%d inbound · %s", len(inConns), ls.BindIP),
					Badge:       ls.L7Proto,
					AccentKind:  "listener",
					Dashed:      true,
					Collapsible: len(peerOrder) > 0,
					Collapsed:   lCollapsed,
					NICName:     nic.Name,
					Direction:   DirListening,
					Proto:       ls.Proto,
					Port:        ls.Port,
					PID:         ls.PID,
					Process:     ls.Process,
					L7Proto:     ls.L7Proto,
					Exposure:    ls.Exposure,
					NICRef:      &nicCopy,
					Conns:       inConns,
					Listener:    &lsCopy,
					W:           204,
					H:           64,
				}
				allNodes = append(allNodes, listenNode)
				childrenOf[nicID] = append(childrenOf[nicID], listenNode)
				edges = append(edges, TreeEdge{
					ID:        nicID + "->" + lid,
					FromID:    nicID,
					ToID:      lid,
					Direction: DirListening,
					Dashed:    true,
					Accent:    "listener",
				})
				if lCollapsed {
					listenNode.HiddenChildren = len(peerOrder)
					continue
				}
				for _, peerIP := range peerOrder {
					pConns := peerConns[peerIP]
					first := pConns[0]
					peerID := fmt.Sprintf("peer:%s:%s", lid, peerIP)
					edgeLbl := fmt.Sprintf("%s :%d", first.L7Proto, first.LocalPort)
					if len(pConns) > 1 {
						edgeLbl = fmt.Sprintf("%s +%d", edgeLbl, len(pConns)-1)
					}
					peerSub := firstNonEmpty(first.PeerHint, first.Process)
					if first.GatewayIP != "" {
						if peerSub != "" {
							peerSub = fmt.Sprintf("%s · via %s", peerSub, first.GatewayIP)
						} else {
							peerSub = "via " + first.GatewayIP
						}
					} else if first.PID > 0 && first.Process != "" {
						peerSub = fmt.Sprintf("%s [PID %d]", first.Process, first.PID)
					}
					peerNode := &TreeNode{
						ID:         peerID,
						ParentID:   lid,
						Level:      3,
						Kind:       NodeKindPeer,
						Title:      peerIP,
						Subtitle:   peerSub,
						MetaLine:   fmt.Sprintf("%s :%d <- :%d", strings.ToUpper(first.Proto), first.LocalPort, first.RemotePort),
						Badge:      first.L7Proto,
						AccentKind: "inbound",
						NICName:    nic.Name,
						GatewayIP:  first.GatewayIP,
						GatewayMAC: first.GatewayMAC,
						RouteCIDR:  first.RouteCIDR,
						RouteRaw:   first.RouteRaw,
						HopKind:    first.HopKind,
						PeerIP:     peerIP,
						Direction:  DirInbound,
						Proto:      first.Proto,
						Port:       first.LocalPort,
						PID:        first.PID,
						Process:    first.Process,
						L7Proto:    first.L7Proto,
						NICRef:     &nicCopy,
						Conns:      pConns,
						W:          204,
						H:          60,
					}
					allNodes = append(allNodes, peerNode)
					childrenOf[lid] = append(childrenOf[lid], peerNode)
					edges = append(edges, TreeEdge{
						ID:        lid + "->" + peerID,
						FromID:    lid,
						ToID:      peerID,
						Label:     AbbreviateEdgeLabel(edgeLbl),
						Direction: DirInbound,
						Accent:    "inbound",
					})
				}
			}

			// Level-2 Idle Listening Socket nodes (group dense >4 idle listeners into a collapsible node)
			groupListeners := len(idleListeners) > 4 && !opts.FocusListenOnly && query == "" && dirFilter != "listening"
			listenParentID := nicID
			listenLevel := 2
			skipIndividualListeners := false
			if groupListeners {
				grpID := "listengrp:" + nic.Name
				grpCollapsed := opts.Collapsed[grpID]
				previewPorts := make([]string, 0, 4)
				for li := 0; li < len(idleListeners) && li < 4; li++ {
					previewPorts = append(previewPorts, fmt.Sprintf(":%d", idleListeners[li].Port))
				}
				sub := strings.Join(previewPorts, ", ")
				if len(idleListeners) > 4 {
					sub += fmt.Sprintf(" +%d", len(idleListeners)-4)
				}
				grpTitle := fmt.Sprintf("LISTEN · %d Ports", len(idleListeners))
				if len(activeListeners) > 0 {
					grpTitle = fmt.Sprintf("Idle LISTEN · %d Ports", len(idleListeners))
				}
				grpNode := &TreeNode{
					ID:             grpID,
					ParentID:       nicID,
					Level:          2,
					Kind:           NodeKindListener,
					Title:          grpTitle,
					Subtitle:       sub,
					MetaLine:       nic.Name + " · TCP/UDP",
					Badge:          "LISTEN",
					AccentKind:     "listener",
					Dashed:         true,
					Collapsible:    true,
					Collapsed:      grpCollapsed,
					HiddenChildren: len(idleListeners),
					NICName:        nic.Name,
					Direction:      DirListening,
					NICRef:         &nicCopy,
					W:              202,
					H:              60,
				}
				allNodes = append(allNodes, grpNode)
				childrenOf[nicID] = append(childrenOf[nicID], grpNode)
				edges = append(edges, TreeEdge{
					ID:        nicID + "->" + grpID,
					FromID:    nicID,
					ToID:      grpID,
					Label:     fmt.Sprintf("%d LISTEN", len(idleListeners)),
					Direction: DirListening,
					Dashed:    true,
					Accent:    "listener",
				})
				if grpCollapsed {
					skipIndividualListeners = true
				} else {
					grpNode.HiddenChildren = 0
					listenParentID = grpID
					listenLevel = 3
				}
			}
			if !skipIndividualListeners {
				for li := range idleListeners {
					ls := idleListeners[li]
					lsCopy := ls
					lid := fmt.Sprintf("listen:%s:%s:%s:%d:%d", nic.Name, ls.Proto, ls.BindIP, ls.Port, li)
					procSub := ls.Process
					if ls.PID > 0 && ls.Process != "" {
						procSub = fmt.Sprintf("%s · PID %d", ls.Process, ls.PID)
					}
					listenNode := &TreeNode{
						ID:         lid,
						ParentID:   listenParentID,
						Level:      listenLevel,
						Kind:       NodeKindListener,
						Title:      fmt.Sprintf("LISTEN :%d", ls.Port),
						Subtitle:   firstNonEmpty(procSub, ls.BindIP),
						MetaLine:   fmt.Sprintf("%s · %s", ls.BindIP, strings.ToUpper(ls.Proto)),
						Badge:      ls.L7Proto,
						AccentKind: "listener",
						Dashed:     true,
						NICName:    nic.Name,
						Direction:  DirListening,
						Proto:      ls.Proto,
						Port:       ls.Port,
						PID:        ls.PID,
						Process:    ls.Process,
						L7Proto:    ls.L7Proto,
						Exposure:   ls.Exposure,
						NICRef:     &nicCopy,
						Listener:   &lsCopy,
						W:          202,
						H:          60,
					}
					allNodes = append(allNodes, listenNode)
					childrenOf[listenParentID] = append(childrenOf[listenParentID], listenNode)
					edgeLbl := fmt.Sprintf("%s :%d", abbreviateEdgeProto(ls.L7Proto), ls.Port)
					if listenParentID != nicID {
						edgeLbl = ""
					}
					edges = append(edges, TreeEdge{
						ID:        listenParentID + "->" + lid,
						FromID:    listenParentID,
						ToID:      lid,
						Label:     edgeLbl,
						Direction: DirListening,
						Dashed:    true,
						Accent:    "listener",
					})
				}
			}
		}

		if len(idleNICs) > 0 {
			grpID := "nicgrp:idle"
			grpCollapsed := opts.Collapsed[grpID]
			names := make([]string, 0, 3)
			for i := 0; i < len(idleNICs) && i < 3; i++ {
				names = append(names, idleNICs[i].Name)
			}
			sub := strings.Join(names, ", ")
			if len(idleNICs) > 3 {
				sub += fmt.Sprintf(" +%d", len(idleNICs)-3)
			}
			grpNode := &TreeNode{
				ID:             grpID,
				ParentID:       hostID,
				Level:          1,
				Kind:           NodeKindNIC,
				Title:          fmt.Sprintf("Idle NICs (%d)", len(idleNICs)),
				Subtitle:       sub,
				MetaLine:       "0 active conns · 0 listeners",
				AccentKind:     string(NICTypeOther),
				Collapsible:    true,
				Collapsed:      grpCollapsed,
				HiddenChildren: len(idleNICs),
				W:              220,
				H:              76,
			}
			allNodes = append(allNodes, grpNode)
			childrenOf[hostID] = append(childrenOf[hostID], grpNode)
			edges = append(edges, TreeEdge{
				ID:     hostID + "->" + grpID,
				FromID: hostID,
				ToID:   grpID,
				Accent: string(NICTypeOther),
			})
			if !grpCollapsed {
				grpNode.HiddenChildren = 0
				for i := range idleNICs {
					nic := idleNICs[i]
					nicCopy := nic
					nid := "nic:" + nic.Name
					nNode := &TreeNode{
						ID:         nid,
						ParentID:   grpID,
						Level:      2,
						Kind:       NodeKindNIC,
						Title:      nic.Name,
						Subtitle:   firstNonEmpty(nic.PrimaryCIDR(), nic.MAC),
						MetaLine:   FormatRateCompact(nic.RxRateBps, nic.TxRateBps),
						AccentKind: string(nic.Type),
						NICName:    nic.Name,
						NICRef:     &nicCopy,
						W:          210,
						H:          72,
					}
					allNodes = append(allNodes, nNode)
					childrenOf[grpID] = append(childrenOf[grpID], nNode)
					edges = append(edges, TreeEdge{
						ID:     grpID + "->" + nid,
						FromID: grpID,
						ToID:   nid,
						Accent: string(nic.Type),
					})
				}
			}
		}
	}

	// Collision-free horizontal tree layout with per-column monotonic bottom tracking.
	const (
		colStartX   float32 = 40
		colGapX     float32 = 136
		colStepX    float32 = 204 + colGapX
		rowGapY     float32 = 22
		subtreeGapY float32 = 24
		topPadY     float32 = 48
	)
	nextY := topPadY
	levelBottom := map[int]float32{}
	var layoutSubtree func(n *TreeNode) (minY, maxY float32)
	layoutSubtree = func(n *TreeNode) (float32, float32) {
		n.X = colStartX + float32(n.Level)*colStepX
		kids := childrenOf[n.ID]
		if len(kids) == 0 {
			y := nextY
			if lb := levelBottom[n.Level]; lb > y {
				y = lb
			}
			n.Y = y
			bottom := n.Y + n.H + rowGapY
			levelBottom[n.Level] = bottom
			if bottom > nextY {
				nextY = bottom
			}
			return n.Y, n.Y + n.H
		}
		var firstMin, lastMax float32
		for i, k := range kids {
			if i > 0 && n.Level <= 1 {
				nextY += subtreeGapY
			}
			mn, mx := layoutSubtree(k)
			if i == 0 || mn < firstMin {
				firstMin = mn
			}
			if mx > lastMax {
				lastMax = mx
			}
		}
		mid := (firstMin + lastMax) * 0.5
		n.Y = mid - n.H*0.5
		if n.Y < topPadY {
			n.Y = topPadY
		}
		if lb := levelBottom[n.Level]; lb > n.Y {
			n.Y = lb
		}
		bottom := n.Y + n.H + rowGapY
		levelBottom[n.Level] = bottom
		if bottom > nextY {
			nextY = bottom
		}
		if n.Y < firstMin {
			firstMin = n.Y
		}
		if n.Y+n.H > lastMax {
			lastMax = n.Y + n.H
		}
		return firstMin, lastMax
	}
	_, maxY := layoutSubtree(hostNode)

	var maxX float32 = 960
	for _, n := range allNodes {
		if right := n.X + n.W + 80; right > maxX {
			maxX = right
		}
	}
	graph.Nodes = allNodes
	graph.Edges = edges
	graph.CanvasW = maxX
	graph.CanvasH = maxY + 90
	if graph.CanvasH < 520 {
		graph.CanvasH = 520
	}
	return graph
}

// DefaultCollapsedNodes keeps up to 2 primary active NICs expanded, collapses
// secondary NICs, and collapses dense (>4) listener groups for an uncluttered initial view.
func DefaultCollapsedNodes(snap HostSnapshot) map[string]bool {
	out := map[string]bool{}
	listenCount := map[string]int{}
	connCount := map[string]int{}
	for _, l := range snap.Listeners {
		listenCount[l.NIC]++
	}
	for _, c := range snap.Connections {
		connCount[c.OutNIC]++
	}
	for nicName, cnt := range listenCount {
		if cnt > 4 {
			out["listengrp:"+nicName] = true
		}
	}
	if len(snap.NICs) > 8 {
		out["nicgrp:idle"] = true
	}
	if len(snap.NICs) <= 2 {
		return out
	}
	expanded := 0
	for _, nic := range snap.NICs {
		active := connCount[nic.Name] > 0 || listenCount[nic.Name] > 0
		if (nic.Type == NICTypeWAN || nic.Type == NICTypeLAN) && active && expanded < 2 {
			expanded++
			continue
		}
		out["nic:"+nic.Name] = true
	}
	return out
}

// BuildSampleSnapshot returns a realistic multi-NIC production gateway snapshot
// suitable for demos, unit tests, and visual verification.
func BuildSampleSnapshot() HostSnapshot {
	return HostSnapshot{
		Hostname:    "prod-gateway-01",
		Username:    "ops",
		HostAddr:    "10.10.0.12",
		OSFamily:    "linux",
		CollectedAt: time.Now(),
		NICs: []NICInfo{
			{Name: "eth0", Type: NICTypeWAN, State: "UP", MAC: "52:54:00:1a:2b:3c", MTU: 1500, IPv4s: []string{"203.0.113.18/24"}, RxRateBps: 42.6 * 1024 * 1024, TxRateBps: 18.2 * 1024 * 1024},
			{Name: "eth1", Type: NICTypeLAN, State: "UP", MAC: "52:54:00:1a:2b:3d", MTU: 1500, IPv4s: []string{"10.10.0.12/24"}, RxRateBps: 118.4 * 1024 * 1024, TxRateBps: 94.1 * 1024 * 1024},
			{Name: "wg0", Type: NICTypeWireGuard, State: "UP", MTU: 1420, IPv4s: []string{"10.88.0.1/24"}, RxRateBps: 8.2 * 1024 * 1024, TxRateBps: 6.4 * 1024 * 1024},
			{Name: "docker0", Type: NICTypeBridge, State: "UP", MAC: "02:42:ac:11:00:01", MTU: 1500, IPv4s: []string{"172.17.0.1/16"}, RxRateBps: 24.5 * 1024 * 1024, TxRateBps: 12.1 * 1024 * 1024},
			{Name: "lo", Type: NICTypeLoopback, State: "UP", MTU: 65536, IPv4s: []string{"127.0.0.1/8"}, RxRateBps: 4.1 * 1024 * 1024, TxRateBps: 4.1 * 1024 * 1024},
		},
		Routes: []RouteEntry{
			{Dst: "0.0.0.0/0", Gateway: "203.0.113.1", Dev: "eth0", Metric: 100, Table: "main", RawLine: "default via 203.0.113.1 dev eth0 metric 100"},
			{Dst: "203.0.113.0/24", Dev: "eth0", Scope: "link", Table: "main", RawLine: "203.0.113.0/24 dev eth0 proto kernel scope link"},
			{Dst: "10.10.0.0/24", Dev: "eth1", Scope: "link", Table: "main", RawLine: "10.10.0.0/24 dev eth1 proto kernel scope link"},
			{Dst: "10.20.0.0/16", Gateway: "10.10.0.254", Dev: "eth1", Metric: 50, Table: "main", RawLine: "10.20.0.0/16 via 10.10.0.254 dev eth1 metric 50"},
			{Dst: "10.88.0.0/24", Dev: "wg0", Scope: "link", Table: "main", RawLine: "10.88.0.0/24 dev wg0 scope link"},
			{Dst: "172.17.0.0/16", Dev: "docker0", Scope: "link", Table: "main", RawLine: "172.17.0.0/16 dev docker0 scope link"},
		},
		Neighbors: []NeighborEntry{
			{Dst: "203.0.113.1", Dev: "eth0", LLAddr: "aa:bb:cc:11:22:33", State: "REACHABLE"},
			{Dst: "10.10.0.254", Dev: "eth1", LLAddr: "ac:1f:6b:99:00:fe", State: "REACHABLE"},
		},
		Connections: []SocketConn{
			{Proto: "tcp", Direction: DirOutbound, LocalIP: "203.0.113.18", LocalPort: 51422, RemoteIP: "140.82.121.4", RemotePort: 443, State: "ESTAB", PID: 3104, Process: "webhook-sync", L7Proto: "HTTPS", PeerHint: "GitHub API", OutNIC: "eth0", HopKind: HopKindGateway, GatewayIP: "203.0.113.1", GatewayMAC: "aa:bb:cc:11:22:33", RouteCIDR: "0.0.0.0/0", RouteRaw: "default via 203.0.113.1 dev eth0 metric 100", RouteMetric: 100},
			{Proto: "udp", Direction: DirOutbound, LocalIP: "203.0.113.18", LocalPort: 49210, RemoteIP: "1.1.1.1", RemotePort: 53, State: "ESTAB", PID: 612, Process: "systemd-resolved", L7Proto: "DNS", PeerHint: "Cloudflare DNS", OutNIC: "eth0", HopKind: HopKindGateway, GatewayIP: "203.0.113.1", GatewayMAC: "aa:bb:cc:11:22:33", RouteCIDR: "0.0.0.0/0", RouteRaw: "default via 203.0.113.1 dev eth0 metric 100", RouteMetric: 100},
			{Proto: "tcp", Direction: DirInbound, LocalIP: "203.0.113.18", LocalPort: 22, RemoteIP: "198.51.100.77", RemotePort: 58314, State: "ESTAB", PID: 4210, Process: "sshd", L7Proto: "SSH", PeerHint: "Admin Workstation", OutNIC: "eth0", HopKind: HopKindOnLink, RouteCIDR: "203.0.113.0/24", RouteRaw: "203.0.113.0/24 dev eth0 proto kernel scope link"},
			{Proto: "tcp", Direction: DirOutbound, LocalIP: "10.10.0.12", LocalPort: 44120, RemoteIP: "10.10.0.45", RemotePort: 5432, State: "ESTAB", PID: 2184, Process: "gateway-svc", L7Proto: "PostgreSQL", PeerHint: "db-primary", OutNIC: "eth1", HopKind: HopKindOnLink, RouteCIDR: "10.10.0.0/24", RouteRaw: "10.10.0.0/24 dev eth1 proto kernel scope link"},
			{Proto: "tcp", Direction: DirOutbound, LocalIP: "10.10.0.12", LocalPort: 44128, RemoteIP: "10.10.0.52", RemotePort: 6379, State: "ESTAB", PID: 2184, Process: "gateway-svc", L7Proto: "Redis", PeerHint: "redis-cluster-01", OutNIC: "eth1", HopKind: HopKindOnLink, RouteCIDR: "10.10.0.0/24", RouteRaw: "10.10.0.0/24 dev eth1 proto kernel scope link"},
			{Proto: "tcp", Direction: DirOutbound, LocalIP: "10.10.0.12", LocalPort: 52804, RemoteIP: "10.20.8.15", RemotePort: 8443, State: "ESTAB", PID: 2184, Process: "gateway-svc", L7Proto: "HTTPS", PeerHint: "payment-core", OutNIC: "eth1", HopKind: HopKindGateway, GatewayIP: "10.10.0.254", GatewayMAC: "ac:1f:6b:99:00:fe", RouteCIDR: "10.20.0.0/16", RouteRaw: "10.20.0.0/16 via 10.10.0.254 dev eth1 metric 50", RouteMetric: 50},
			{Proto: "tcp", Direction: DirOutbound, LocalIP: "10.88.0.1", LocalPort: 38210, RemoteIP: "10.88.0.9", RemotePort: 8080, State: "ESTAB", PID: 2184, Process: "gateway-svc", L7Proto: "gRPC", PeerHint: "edge-tokyo", OutNIC: "wg0", HopKind: HopKindWGTunnel, RouteCIDR: "10.88.0.0/24", RouteRaw: "10.88.0.0/24 dev wg0 scope link"},
			{Proto: "tcp", Direction: DirOutbound, LocalIP: "172.17.0.1", LocalPort: 39100, RemoteIP: "172.17.0.3", RemotePort: 8080, State: "ESTAB", PID: 2184, Process: "gateway-svc", L7Proto: "gRPC", PeerHint: "api-worker-01", OutNIC: "docker0", HopKind: HopKindBridge, RouteCIDR: "172.17.0.0/16", RouteRaw: "172.17.0.0/16 dev docker0 scope link"},
			{Proto: "tcp", Direction: DirInbound, LocalIP: "172.17.0.1", LocalPort: 9100, RemoteIP: "172.17.0.5", RemotePort: 46112, State: "ESTAB", PID: 1120, Process: "node_exporter", L7Proto: "Metrics", PeerHint: "prometheus", OutNIC: "docker0", HopKind: HopKindBridge, RouteCIDR: "172.17.0.0/16", RouteRaw: "172.17.0.0/16 dev docker0 scope link"},
		},
		Listeners: []SocketListener{
			{Proto: "tcp", BindIP: "0.0.0.0", Port: 443, NIC: "eth0", Exposure: ExposurePublic, PID: 1042, Process: "nginx", L7Proto: "HTTPS"},
			{Proto: "tcp", BindIP: "10.10.0.12", Port: 8080, NIC: "eth1", Exposure: ExposureLAN, PID: 2184, Process: "gateway-svc", L7Proto: "gRPC"},
			{Proto: "udp", BindIP: "0.0.0.0", Port: 51820, NIC: "wg0", Exposure: ExposurePublic, PID: 0, Process: "wireguard-kernel", L7Proto: "WireGuard"},
			{Proto: "tcp", BindIP: "127.0.0.1", Port: 22, NIC: "lo", Exposure: ExposureLoopback, PID: 892, Process: "sshd", L7Proto: "SSH"},
			{Proto: "tcp", BindIP: "127.0.0.1", Port: 6379, NIC: "lo", Exposure: ExposureLoopback, PID: 904, Process: "redis-server", L7Proto: "Redis"},
		},
	}
}

// FormatRateCompact formats RX/TX bytes-per-second for compact NIC card display.
func FormatRateCompact(rxBps, txBps float64) string {
	if rxBps+txBps <= 0 {
		return "Idle · 0 B/s"
	}
	return fmt.Sprintf("RX %s/s · TX %s/s", humanBytesFloat(rxBps), humanBytesFloat(txBps))
}

// FormatShortBytes formats a byte count into a compact human-readable string.
func FormatShortBytes(b uint64) string {
	if b >= 1024*1024*1024 {
		return fmt.Sprintf("%.1f GB", float64(b)/(1024*1024*1024))
	}
	if b >= 1024*1024 {
		return fmt.Sprintf("%.1f MB", float64(b)/(1024*1024))
	}
	if b >= 1024 {
		return fmt.Sprintf("%.1f KB", math.Round(float64(b)/102.4)/10.0)
	}
	return fmt.Sprintf("%d B", b)
}

// AbbreviateEdgeLabel shortens verbose L7 protocol names inside mid-edge pill badges.
func AbbreviateEdgeLabel(lbl string) string {
	parts := strings.SplitN(strings.TrimSpace(lbl), " ", 2)
	if len(parts) == 2 {
		return abbreviateEdgeProto(parts[0]) + " " + parts[1]
	}
	return abbreviateEdgeProto(lbl)
}

func abbreviateEdgeProto(proto string) string {
	switch strings.ToLower(strings.TrimSpace(proto)) {
	case "wireguard":
		return "WG"
	case "postgresql":
		return "PG"
	case "metrics":
		return "Prom"
	case "elasticsearch":
		return "ES"
	default:
		return proto
	}
}

func formatHopPresentation(kind HopKind, gwIP, cidr string, metric int) (title, sub, badge, accent string) {
	switch kind {
	case HopKindGateway:
		title = "GW " + gwIP
		if cidr == "0.0.0.0/0" || cidr == "::/0" {
			sub = "Default Route · " + cidr
		} else {
			sub = "Route · " + cidr
		}
		if metric > 0 {
			sub += fmt.Sprintf(" · m%d", metric)
		}
		return title, sub, "GATEWAY", "gateway"
	case HopKindWGTunnel:
		return "WG Tunnel", firstNonEmpty(cidr, "WireGuard Mesh"), "WG", "wireguard"
	case HopKindBridge:
		return "Bridge Subnet", firstNonEmpty(cidr, "Container Bridge"), "BRIDGE", "bridge"
	default:
		return "Direct On-Link", firstNonEmpty(cidr, "Local Subnet"), "ON-LINK", "onlink"
	}
}

func humanBytesFloat(b float64) string {
	switch {
	case b >= 1024*1024*1024:
		return fmt.Sprintf("%.1f GB", b/(1024*1024*1024))
	case b >= 1024*1024:
		return fmt.Sprintf("%.1f MB", b/(1024*1024))
	case b >= 1024:
		return fmt.Sprintf("%.1f KB", b/1024)
	default:
		return fmt.Sprintf("%.0f B", b)
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

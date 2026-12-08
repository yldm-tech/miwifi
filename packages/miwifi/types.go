package miwifi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// FlexString unmarshals JSON strings, numbers, or booleans into a string.
type FlexString string

func (f *FlexString) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || bytes.Equal(b, []byte("null")) {
		*f = ""
		return nil
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		*f = FlexString(s)
		return nil
	}
	*f = FlexString(strings.TrimSpace(string(b)))
	return nil
}

// FlexInt unmarshals JSON numbers or numeric strings into an int64.
type FlexInt int64

func (f *FlexInt) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || bytes.Equal(b, []byte("null")) || bytes.Equal(b, []byte(`""`)) {
		*f = 0
		return nil
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		s = strings.TrimSpace(s)
		if s == "" {
			*f = 0
			return nil
		}
		if v, err := strconv.ParseInt(s, 10, 64); err == nil {
			*f = FlexInt(v)
			return nil
		}
		if fv, err := strconv.ParseFloat(s, 64); err == nil {
			*f = FlexInt(int64(fv))
			return nil
		}
		return fmt.Errorf("invalid FlexInt %q", s)
	}
	if v, err := strconv.ParseInt(string(b), 10, 64); err == nil {
		*f = FlexInt(v)
		return nil
	}
	fv, err := strconv.ParseFloat(string(b), 64)
	if err != nil {
		return err
	}
	*f = FlexInt(int64(fv))
	return nil
}

// FlexFloat unmarshals JSON numbers or numeric strings into a float64.
type FlexFloat float64

func (f *FlexFloat) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || bytes.Equal(b, []byte("null")) || bytes.Equal(b, []byte(`""`)) {
		*f = 0
		return nil
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		s = strings.TrimSpace(s)
		if s == "" {
			*f = 0
			return nil
		}
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return err
		}
		*f = FlexFloat(v)
		return nil
	}
	v, err := strconv.ParseFloat(string(b), 64)
	if err != nil {
		return err
	}
	*f = FlexFloat(v)
	return nil
}

// APIResponse is the standard envelope for MiWiFi LuCI API responses.
type APIResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg,omitempty"`
}

// InitInfo is returned by /cgi-bin/luci/api/xqsystem/init_info without auth.
type InitInfo struct {
	Code          int        `json:"code"`
	Hardware      string     `json:"hardware"`
	Model         string     `json:"model"`
	ROMVersion    string     `json:"romversion"`
	RouterName    string     `json:"routername"`
	DisplayName   string     `json:"displayName"`
	ID            string     `json:"id"`
	RouterID      string     `json:"routerId"`
	CountryCode   string     `json:"countrycode"`
	Language      string     `json:"language"`
	IsSupportMesh FlexInt    `json:"isSupportMesh"`
	SecAcc        FlexInt    `json:"secAcc"`
	Inited        FlexInt    `json:"inited"`
	Bound         FlexInt    `json:"bound"`
	IsRedmi       FlexInt    `json:"isRedmi"`
	Connect       FlexInt    `json:"connect"`
	Extra         FlexString `json:"-"`
}

// LoginResponse is returned by /cgi-bin/luci/api/xqsystem/login.
type LoginResponse struct {
	Code  int    `json:"code"`
	Msg   string `json:"msg,omitempty"`
	Token string `json:"token"`
	URL   string `json:"url"`
}

// SystemStatus is returned by /api/misystem/status.
type SystemStatus struct {
	Code        int `json:"code"`
	Temperature int `json:"temperature"`
	UpTime      FlexFloat `json:"upTime"`
	Hardware    struct {
		MAC      string `json:"mac"`
		Platform string `json:"platform"`
		Version  string `json:"version"`
		Channel  string `json:"channel"`
		SN       string `json:"sn"`
	} `json:"hardware"`
	CPU struct {
		Core int       `json:"core"`
		Hz   string    `json:"hz"`
		Load FlexFloat `json:"load"`
	} `json:"cpu"`
	Mem struct {
		Usage FlexFloat `json:"usage"`
		Total string    `json:"total"`
		Hz    string    `json:"hz"`
		Type  string    `json:"type"`
	} `json:"mem"`
	Count struct {
		All               int `json:"all"`
		Online            int `json:"online"`
		AllWithoutMesh    int `json:"all_without_mash"`
		OnlineWithoutMesh int `json:"online_without_mash"`
	} `json:"count"`
	WAN struct {
		DownSpeed    FlexInt `json:"downspeed"`
		UpSpeed      FlexInt `json:"upspeed"`
		MaxDownSpeed FlexInt `json:"maxdownloadspeed"`
		MaxUpSpeed   FlexInt `json:"maxuploadspeed"`
		Download     FlexInt `json:"download"`
		Upload       FlexInt `json:"upload"`
	} `json:"wan"`
}

// WANInfo is returned by /api/xqnetwork/wan_info.
type WANInfo struct {
	Code int `json:"code"`
	Info struct {
		MAC      string  `json:"mac"`
		MTU      FlexInt `json:"mtu"`
		GateWay  string  `json:"gateWay"`
		DNSAddrs string  `json:"dnsAddrs"`
		DNS1     string  `json:"dnsAddrs1"`
		Status   FlexInt `json:"status"`
		Link     FlexInt `json:"link"`
		Uptime   FlexInt `json:"uptime"`
		Details  struct {
			WANType string `json:"wanType"`
			IfName  string `json:"ifname"`
		} `json:"details"`
		IPv4 []struct {
			IP   string `json:"ip"`
			Mask string `json:"mask"`
		} `json:"ipv4"`
		IPv6Info struct {
			WANType string `json:"wanType"`
		} `json:"ipv6_info"`
	} `json:"info"`
}

// LANInfo is returned by /api/xqnetwork/lan_info.
type LANInfo struct {
	Code int `json:"code"`
	Info struct {
		MAC    string  `json:"mac"`
		Uptime FlexInt `json:"uptime"`
		Status FlexInt `json:"status"`
		IPv4   []struct {
			IP   string `json:"ip"`
			Mask string `json:"mask"`
		} `json:"ipv4"`
	} `json:"info"`
}

// LANDHCP is returned by /api/xqnetwork/lan_dhcp.
type LANDHCP struct {
	Code int `json:"code"`
	Info struct {
		Start     FlexInt `json:"start"`
		Limit     FlexInt `json:"limit"`
		LeaseTime string  `json:"leasetime"`
		Ignore    FlexInt `json:"ignore"`
		LANIP     []struct {
			IP   string `json:"ip"`
			Mask string `json:"mask"`
		} `json:"lanIp"`
	} `json:"info"`
}

// WiFiDetailAll is returned by /api/xqnetwork/wifi_detail_all.
type WiFiDetailAll struct {
	Code int        `json:"code"`
	BSD  FlexInt    `json:"bsd"`
	Info []WiFiBand `json:"info"`
}

// WiFiBand represents one radio band (index 0 = 2.4G, index 1 = 5G).
type WiFiBand struct {
	IfName      string     `json:"ifname"`
	Device      string     `json:"device"`
	SSID        string     `json:"ssid"`
	Password    string     `json:"password"`
	Encryption  string     `json:"encryption"`
	Channel     FlexString `json:"channel"`
	Bandwidth   FlexString `json:"bandwidth"`
	TxPwr       string     `json:"txpwr"`
	Hidden      FlexString `json:"hidden"`
	Status      FlexString `json:"status"`
	BSD         FlexString `json:"bsd"`
	AX          FlexString `json:"ax"`
	Mode        FlexString `json:"mode"`
	ChannelInfo struct {
		Channel   FlexInt `json:"channel"`
		Bandwidth FlexInt `json:"bandwidth"`
	} `json:"channelInfo"`
}

// WiFiPatch specifies optional changes to one band or shared BSD setting.
type WiFiPatch struct {
	Band       string // "2g", "5g", or "all"
	BSD        *bool
	On         *bool
	SSID       *string
	Password   *string
	Encryption *string
	Channel    *string
	Bandwidth  *string
	Hidden     *bool
	TxPwr      *string
}

// DeviceList is returned by /api/misystem/devicelist.
type DeviceList struct {
	Code int      `json:"code"`
	MAC  string   `json:"mac"`
	List []Device `json:"list"`
}

// Device describes a client known to the router.
type Device struct {
	MAC       string `json:"mac"`
	Name      string `json:"name"`
	OrigName  string `json:"oname"`
	Online    int    `json:"online"`
	IsAP      int    `json:"isap"`
	Type      int    `json:"type"`
	Parent    string `json:"parent"`
	Authority struct {
		WAN     int `json:"wan"`
		LAN     int `json:"lan"`
		Admin   int `json:"admin"`
		PriDisk int `json:"pridisk"`
	} `json:"authority"`
	IP []struct {
		IP        string  `json:"ip"`
		Active    int     `json:"active"`
		DownSpeed FlexInt `json:"downspeed"`
		UpSpeed   FlexInt `json:"upspeed"`
		Online    FlexInt `json:"online"`
	} `json:"ip"`
	Statistics struct {
		DownSpeed FlexInt `json:"downspeed"`
		UpSpeed   FlexInt `json:"upspeed"`
		Online    FlexInt `json:"online"`
	} `json:"statistics"`
}

// PrimaryIP returns the active IPv4 address if present, otherwise the first IP.
func (d Device) PrimaryIP() string {
	for _, entry := range d.IP {
		if entry.Active == 1 && entry.IP != "" {
			return entry.IP
		}
	}
	if len(d.IP) > 0 {
		return d.IP[0].IP
	}
	return ""
}

// DisplayName returns the friendly name or original hostname.
func (d Device) DisplayName() string {
	if strings.TrimSpace(d.Name) != "" {
		return d.Name
	}
	if strings.TrimSpace(d.OrigName) != "" {
		return d.OrigName
	}
	return d.MAC
}

// QoSInfo is returned by /api/misystem/qos_info.
type QoSInfo struct {
	Code   int `json:"code"`
	Status struct {
		On   int `json:"on"`
		Mode int `json:"mode"`
	} `json:"status"`
	Band struct {
		Upload   FlexFloat `json:"upload"`
		Download FlexFloat `json:"download"`
	} `json:"band"`
	List []struct {
		MAC  string `json:"mac"`
		Name string `json:"name"`
		QoS  struct {
			MaxUp   FlexFloat `json:"maxup"`
			MaxDown FlexFloat `json:"maxdown"`
			UpMax   FlexFloat `json:"upmax"`
			DownMax FlexFloat `json:"downmax"`
		} `json:"qos"`
	} `json:"list"`
}

// MACBindInfo is returned by /api/xqnetwork/macbind_info.
type MACBindInfo struct {
	Code int       `json:"code"`
	List []MACBind `json:"list"`
}

// MACBind is a static DHCP IP-to-MAC binding entry.
type MACBind struct {
	MAC  string `json:"mac"`
	IP   string `json:"ip"`
	Name string `json:"name"`
	Tag  int    `json:"tag,omitempty"`
}

// PortForwardList is returned by /api/xqnetwork/portforward.
type PortForwardList struct {
	Code   int               `json:"code"`
	Status int               `json:"status"`
	List   []PortForwardRule `json:"list"`
}

// PortForwardRule represents either a single-port (ftype=1) or port-range (ftype=2) NAT rule.
type PortForwardRule struct {
	Name    string     `json:"name"`
	Proto   FlexInt    `json:"proto"` // 1=TCP, 2=UDP, 3=TCP+UDP
	SrcPort FlexString `json:"srcport"`
	Dest    struct {
		IP   string     `json:"ip"`
		Port FlexString `json:"port"`
	} `json:"dest"`
	// Range rules (ftype=2) expose fport/tport or srcport object depending on firmware.
	FPort FlexString `json:"fport,omitempty"`
	TPort FlexString `json:"tport,omitempty"`
}

// TopoGraph is returned by /api/misystem/topo_graph.
type TopoGraph struct {
	Code  int       `json:"code"`
	Show  int       `json:"show"`
	Graph TopoNode  `json:"graph"`
}

// TopoNode represents the main router or a Mesh leaf node.
type TopoNode struct {
	Name     string     `json:"name"`
	SSID     string     `json:"ssid"`
	IP       string     `json:"ip"`
	Hardware string     `json:"hardware"`
	Locale   string     `json:"locale"`
	Channel  string     `json:"channel"`
	Mode     FlexInt    `json:"mode"`
	Onlines  FlexInt    `json:"onlines"`
	Internet FlexInt    `json:"internet"`
	LinkType string     `json:"link_type"`
	Signal   FlexString `json:"signal"`
	Version  string     `json:"version"`
	// ReNumber is the number of Mesh nodes already added, reported on the main router only; the router web UI refuses to add more once it reaches MaxMeshNodes.
	ReNumber FlexInt    `json:"renumber"`
	Leafs    []TopoNode `json:"leafs"`
}

// MaxMeshNodes is the most Mesh nodes the router web UI lets one main router add.
const MaxMeshNodes = 9

// MeshLocations are the placement labels the router web UI offers when adding a Mesh node; add_mesh_node stores the chosen one as the node's locale.
var MeshLocations = []string{"客厅", "主卧", "次卧", "书房", "厨房", "办公室", "地下室", "卫生间", "阁楼", "阳台", "餐厅"}

// MeshCandidate is a node found by /api/xqnetwork/scan_mesh_node that is ready to join this router's Mesh network.
type MeshCandidate struct {
	MAC   string  `json:"mac"`
	RSSI  FlexInt `json:"rssi"`
	SSID  string  `json:"ssid"`
	Model string  `json:"model"`
}

// MeshScanResult is returned by /api/xqnetwork/scan_mesh_node.
type MeshScanResult struct {
	Code int             `json:"code"`
	List []MeshCandidate `json:"list"`
}

// MeshAddStatus is the progress reported by /api/xqnetwork/get_addnode_status.
type MeshAddStatus int

const (
	MeshAddSucceeded  MeshAddStatus = 0
	MeshAddConnecting MeshAddStatus = 1
	MeshAddSyncing    MeshAddStatus = 2
	MeshAddExtending  MeshAddStatus = 3
	MeshAddFailed     MeshAddStatus = 4
)

// Done reports whether the add has finished, successfully or not.
func (s MeshAddStatus) Done() bool { return s == MeshAddSucceeded || s == MeshAddFailed }

func (s MeshAddStatus) String() string {
	switch s {
	case MeshAddSucceeded:
		return "added"
	case MeshAddConnecting:
		return "connecting to the node"
	case MeshAddSyncing:
		return "syncing Mesh configuration"
	case MeshAddExtending:
		return "extending the Mesh network"
	case MeshAddFailed:
		return "failed"
	default:
		return fmt.Sprintf("unknown status %d", int(s))
	}
}

// WANPort names a physical port that can carry the WAN on routers with a selectable WAN port, as the RA72 web UI offers: the 2.5G port (the default) or the 1G port. The other port then works as a LAN port.
type WANPort string

const (
	WANPort2_5G WANPort = "2.5G"
	WANPort1G   WANPort = "1G"
)

// WANPorts lists the selectable WAN ports in the order the router web UI shows them.
var WANPorts = []WANPort{WANPort2_5G, WANPort1G}

// NetMode is a router's work mode as /api/xqnetwork/get_netmode reports it; 0-2 match the mode options of the router web UI's work mode switch, and the web UI treats 4 as Mesh mode (a Mesh main router), where it refuses to switch to repeater mode.
type NetMode int

const (
	NetModeRouter           NetMode = 0
	NetModeWirelessRepeater NetMode = 1
	NetModeWiredAP          NetMode = 2
	NetModeMesh             NetMode = 4
)

func (m NetMode) String() string {
	switch m {
	case NetModeRouter:
		return "router"
	case NetModeWirelessRepeater:
		return "wireless repeater"
	case NetModeWiredAP:
		return "wired AP"
	case NetModeMesh:
		return "Mesh router"
	default:
		return fmt.Sprintf("unknown mode %d", int(m))
	}
}

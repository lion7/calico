// Copyright (c) 2026 Tigera, Inc. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package validation_test

import (
	"testing"

	v3 "github.com/projectcalico/api/pkg/apis/projectcalico/v3"
	"github.com/projectcalico/api/pkg/lib/numorstring"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func TestBGPPeer_Validation(t *testing.T) {
	tests := []struct {
		name    string
		obj     client.Object
		wantErr string
	}{
		{
			name: "node and nodeSelector both set is rejected",
			obj: &v3.BGPPeer{
				ObjectMeta: metav1.ObjectMeta{Name: uniqueName("bgppeer")},
				Spec: v3.BGPPeerSpec{
					Node:         "mynode",
					NodeSelector: "all()",
					PeerIP:       "10.0.0.1",
					ASNumber:     numorstring.ASNumber(64512),
				},
			},
			wantErr: "node and nodeSelector cannot both be set",
		},
		{
			name: "peerIP and peerSelector both set is rejected",
			obj: &v3.BGPPeer{
				ObjectMeta: metav1.ObjectMeta{Name: uniqueName("bgppeer")},
				Spec: v3.BGPPeerSpec{
					PeerIP:       "10.0.0.1",
					PeerSelector: "all()",
					ASNumber:     numorstring.ASNumber(64512),
				},
			},
			wantErr: "peerIP and peerSelector cannot both be set",
		},
		{
			name: "peerSelector with asNumber is rejected",
			obj: &v3.BGPPeer{
				ObjectMeta: metav1.ObjectMeta{Name: uniqueName("bgppeer")},
				Spec: v3.BGPPeerSpec{
					PeerSelector: "all()",
					ASNumber:     numorstring.ASNumber(64512),
				},
			},
			wantErr: "asNumber must be empty when peerSelector is set",
		},
		{
			name: "localWorkloadSelector with peerIP is rejected",
			obj: &v3.BGPPeer{
				ObjectMeta: metav1.ObjectMeta{Name: uniqueName("bgppeer")},
				Spec: v3.BGPPeerSpec{
					LocalWorkloadSelector: "all()",
					PeerIP:                "10.0.0.1",
					ASNumber:              numorstring.ASNumber(64512),
				},
			},
			wantErr: "peerIP must be empty when localWorkloadSelector is set",
		},
		{
			name: "localWorkloadSelector with peerSelector is rejected",
			obj: &v3.BGPPeer{
				ObjectMeta: metav1.ObjectMeta{Name: uniqueName("bgppeer")},
				Spec: v3.BGPPeerSpec{
					LocalWorkloadSelector: "all()",
					PeerSelector:          "all()",
					ASNumber:              numorstring.ASNumber(64512),
				},
			},
			wantErr: "peerSelector must be empty when localWorkloadSelector is set",
		},
		{
			name: "localWorkloadSelector without asNumber is rejected",
			obj: &v3.BGPPeer{
				ObjectMeta: metav1.ObjectMeta{Name: uniqueName("bgppeer")},
				Spec: v3.BGPPeerSpec{
					LocalWorkloadSelector: "all()",
				},
			},
			wantErr: "asNumber is required when localWorkloadSelector is set",
		},
		{
			name: "localWorkloadSelector with asNumber is accepted",
			obj: &v3.BGPPeer{
				ObjectMeta: metav1.ObjectMeta{Name: uniqueName("bgppeer")},
				Spec: v3.BGPPeerSpec{
					LocalWorkloadSelector: "all()",
					ASNumber:              numorstring.ASNumber(64512),
				},
			},
		},
		{
			name: "reachableBy without peerIP is rejected",
			obj: &v3.BGPPeer{
				ObjectMeta: metav1.ObjectMeta{Name: uniqueName("bgppeer")},
				Spec: v3.BGPPeerSpec{
					PeerSelector: "all()",
					ReachableBy:  "10.0.0.254",
				},
			},
			wantErr: "reachableBy must be empty when peerIP is empty",
		},
		{
			name: "reachableBy with peerIP is accepted",
			obj: &v3.BGPPeer{
				ObjectMeta: metav1.ObjectMeta{Name: uniqueName("bgppeer")},
				Spec: v3.BGPPeerSpec{
					PeerIP:      "10.0.0.1",
					ASNumber:    numorstring.ASNumber(64512),
					ReachableBy: "10.0.0.254",
				},
			},
		},
		{
			name: "keepOriginalNextHop with nextHopMode is rejected",
			obj: &v3.BGPPeer{
				ObjectMeta: metav1.ObjectMeta{Name: uniqueName("bgppeer")},
				Spec: v3.BGPPeerSpec{
					PeerIP:              "10.0.0.1",
					ASNumber:            numorstring.ASNumber(64512),
					KeepOriginalNextHop: true,
					NextHopMode:         ptr.To(v3.NextHopMode(v3.NextHopModeSelf)),
				},
			},
			wantErr: "keepOriginalNextHop and nextHopMode cannot both be set",
		},
		{
			name: "keepOriginalNextHop alone is accepted",
			obj: &v3.BGPPeer{
				ObjectMeta: metav1.ObjectMeta{Name: uniqueName("bgppeer")},
				Spec: v3.BGPPeerSpec{
					PeerIP:              "10.0.0.1",
					ASNumber:            numorstring.ASNumber(64512),
					KeepOriginalNextHop: true,
				},
			},
		},
		{
			name: "nextHopMode alone is accepted",
			obj: &v3.BGPPeer{
				ObjectMeta: metav1.ObjectMeta{Name: uniqueName("bgppeer")},
				Spec: v3.BGPPeerSpec{
					PeerIP:      "10.0.0.1",
					ASNumber:    numorstring.ASNumber(64512),
					NextHopMode: ptr.To(v3.NextHopMode(v3.NextHopModeKeep)),
				},
			},
		},
		{
			name: "peerInterface with link-local peerIP is accepted",
			obj: &v3.BGPPeer{
				ObjectMeta: metav1.ObjectMeta{Name: uniqueName("bgppeer")},
				Spec: v3.BGPPeerSpec{
					Node:          "mynode",
					PeerIP:        "fe80::1",
					PeerInterface: "eno1",
					ASNumber:      numorstring.ASNumber(64512),
				},
			},
		},
		{
			name: "peerInterface without peerIP is rejected",
			obj: &v3.BGPPeer{
				ObjectMeta: metav1.ObjectMeta{Name: uniqueName("bgppeer")},
				Spec: v3.BGPPeerSpec{
					PeerInterface: "eno1",
					ASNumber:      numorstring.ASNumber(64512),
				},
			},
			wantErr: "peerInterface requires a link-local peerIP to be set",
		},
		{
			name: "peerInterface with peerSelector is rejected",
			obj: &v3.BGPPeer{
				ObjectMeta: metav1.ObjectMeta{Name: uniqueName("bgppeer")},
				Spec: v3.BGPPeerSpec{
					PeerInterface: "eno1",
					PeerSelector:  "all()",
				},
			},
			wantErr: "peerInterface and peerSelector cannot both be set",
		},
		{
			name: "peerInterface with localWorkloadSelector is rejected",
			obj: &v3.BGPPeer{
				ObjectMeta: metav1.ObjectMeta{Name: uniqueName("bgppeer")},
				Spec: v3.BGPPeerSpec{
					PeerIP:                "fe80::1",
					PeerInterface:         "eno1",
					LocalWorkloadSelector: "all()",
					ASNumber:              numorstring.ASNumber(64512),
				},
			},
			wantErr: "peerInterface and localWorkloadSelector cannot both be set",
		},
		{
			name: "peerInterface with ttlSecurity is rejected",
			obj: &v3.BGPPeer{
				ObjectMeta: metav1.ObjectMeta{Name: uniqueName("bgppeer")},
				Spec: v3.BGPPeerSpec{
					PeerIP:        "fe80::1",
					PeerInterface: "eno1",
					ASNumber:      numorstring.ASNumber(64512),
					TTLSecurity:   ptr.To(uint8(1)),
				},
			},
			wantErr: "ttlSecurity cannot be set with peerInterface",
		},
		{
			name: "peerInterface with reachableBy is rejected",
			obj: &v3.BGPPeer{
				ObjectMeta: metav1.ObjectMeta{Name: uniqueName("bgppeer")},
				Spec: v3.BGPPeerSpec{
					PeerIP:        "fe80::1",
					PeerInterface: "eno1",
					ASNumber:      numorstring.ASNumber(64512),
					ReachableBy:   "fe80::2",
				},
			},
			wantErr: "reachableBy cannot be set with peerInterface",
		},
		{
			name: "peerInterface with invalid characters is rejected",
			obj: &v3.BGPPeer{
				ObjectMeta: metav1.ObjectMeta{Name: uniqueName("bgppeer")},
				Spec: v3.BGPPeerSpec{
					PeerIP:        "fe80::1",
					PeerInterface: "eno1/bad",
					ASNumber:      numorstring.ASNumber(64512),
				},
			},
			wantErr: "should match",
		},
		{
			name: "peerInterface with global IPv6 peerIP is rejected",
			obj: &v3.BGPPeer{
				ObjectMeta: metav1.ObjectMeta{Name: uniqueName("bgppeer")},
				Spec: v3.BGPPeerSpec{
					Node:          "mynode",
					PeerIP:        "2001:db8::1",
					PeerInterface: "eno1",
					ASNumber:      numorstring.ASNumber(64512),
				},
			},
			wantErr: "peerInterface requires a link-local (fe80::/10) IPv6 peerIP",
		},
		{
			name: "peerInterface with IPv4 peerIP is rejected",
			obj: &v3.BGPPeer{
				ObjectMeta: metav1.ObjectMeta{Name: uniqueName("bgppeer")},
				Spec: v3.BGPPeerSpec{
					Node:          "mynode",
					PeerIP:        "192.168.1.1",
					PeerInterface: "eno1",
					ASNumber:      numorstring.ASNumber(64512),
				},
			},
			wantErr: "peerInterface requires a link-local (fe80::/10) IPv6 peerIP",
		},
		{
			name: "peerInterface with bracketed link-local peerIP and port is accepted",
			obj: &v3.BGPPeer{
				ObjectMeta: metav1.ObjectMeta{Name: uniqueName("bgppeer")},
				Spec: v3.BGPPeerSpec{
					Node:          "mynode",
					PeerIP:        "[fe80::1]:179",
					PeerInterface: "eno1",
					ASNumber:      numorstring.ASNumber(64512),
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantErr != "" {
				expectCreateFails(t, tt.obj, tt.wantErr)
			} else {
				expectCreateSucceeds(t, tt.obj)
			}
		})
	}
}

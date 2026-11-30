// SPDX-License-Identifier: Apache-2.0

package web

// face is someone shown by picture: a round avatar, the full name on hover.
type face struct {
	Sub, Name string
	// AvatarVersion names the picture; "" means the placeholder.
	AvatarVersion string
}

func (s *Server) face(sub string) *face {
	name := s.userName(sub)
	return &face{Sub: sub, Name: name, AvatarVersion: s.Users.AvatarVersion(sub)}
}

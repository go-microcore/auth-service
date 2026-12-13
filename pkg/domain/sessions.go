// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package domain

type (
	// Session stores a user session snapshot.
	Session struct {
		Device   string
		JTI      string
		Issued   string
		Metadata SessionMetadata
	}

	// SessionMetadata contains browser and device session details.
	SessionMetadata struct {
		Location       string
		IP             string
		UserAgent      string
		OSFullName     string
		OSName         string
		OSVersion      string
		Platform       string
		Model          string
		BrowserName    string
		BrowserVersion string
		EngineName     string
		EngineVersion  string
	}
)

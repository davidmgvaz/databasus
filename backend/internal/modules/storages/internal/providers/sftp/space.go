package sftp

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/pkg/sftp"

	"databasus-backend/internal/modules/storages/internal/providers"
)

func (p *Provider) GetSpace(ctx context.Context, location providers.Location) (providers.Space, error) {
	server, err := p.newSftpServer(location)
	if err != nil {
		return providers.Space{}, err
	}

	return server.getSpace(ctx)
}

// getSpace dials its own session, like testConnection, so a slow reading never holds a pooled session
// a backup waits for.
func (s *sftpServer) getSpace(ctx context.Context) (providers.Space, error) {
	sftpClient, sshClient, err := s.connectWithContext(ctx, sftpTestConnectTimeout)
	if err != nil {
		return providers.Space{}, fmt.Errorf("failed to connect to SFTP: %w", err)
	}

	session := &sftpSession{sshClient: sshClient, sftpClient: sftpClient}
	defer closeSession(session)

	// The SFTP client takes no context, so the deadline is enforced by closing the session.
	stopCloseOnDeadline := context.AfterFunc(ctx, func() {
		closeSession(session)
	})
	defer stopCloseOnDeadline()

	fileSystem, err := sftpClient.StatVFS(s.getMeasuredPath())

	var statusError *sftp.StatusError
	if errors.As(err, &statusError) && statusError.FxCode() == sftp.ErrSSHFxOpUnsupported {
		return providers.Space{}, providers.ErrSpaceNotReported
	}

	if err != nil {
		return providers.Space{}, fmt.Errorf("failed to read SFTP space: %w", err)
	}

	return providers.Space{
		TotalBytes: int64(fileSystem.Blocks * fileSystem.Frsize),
		UsedBytes:  int64((fileSystem.Blocks - fileSystem.Bfree) * fileSystem.Frsize),
		FreeBytes:  int64(fileSystem.Bavail * fileSystem.Frsize),
		VolumeID:   "",
	}, nil
}

func (s *sftpServer) getMeasuredPath() string {
	if s.settings.Path == "" {
		return "."
	}

	return "/" + strings.Trim(s.settings.Path, "/")
}

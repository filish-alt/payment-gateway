package foundation

import (
	"context"
	"paymentgateway/internal/constant/errors"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/nexus.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func INITNexus(log logit.Logger) nexus.NexusManager {
	//initiate nexuses
	wsManager, err := nexus.NewManager(nexus.ManagerConfig{
		Logger: log.GetZapLogger().Named("nexus"),
	}, nexus.ManagerOptions{
		AcknowledgeSentMessages:     false,
		AcknowledgeRecievedMessages: false,
	})
	wsManager.OnConnect(func(ctx context.Context, c *nexus.Client) {
		roomID, Ok := ctx.Value("payment_verification_id").(string)
		if !Ok {
			err := errors.ErrInvalidUserInput.New("ID must be of type String")
			log.Error(context.Background(), "ID must be of type String", zap.String("client_room", roomID), zap.Error(err))

			return
		}

		_, err := uuid.Parse(roomID)
		if err != nil {
			err := errors.ErrInvalidUserInput.Wrap(err, "ID must be of type UUID")
			log.Error(context.Background(), "ID must be of type UUID", zap.Error(err))

			return
		}

		c.Room = roomID
		if Ok := wsManager.JoinRoom(roomID, c); !Ok {
			err := errors.ErrInvalidUserInput.New("unable to join room")
			log.Error(context.Background(), "unable to join room", zap.Error(err))

			return
		}

		log.Info(context.Background(), "client Room created", zap.String("client_room", c.Room))
	})

	if err != nil {
		log.Warn(context.Background(), "the nexus manager is not initialized")
		return nil
	}

	return wsManager
}

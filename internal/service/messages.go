package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"whatsapp-api/internal/provider"
	"whatsapp-api/internal/repository"
	"whatsapp-api/model"
	entity "whatsapp-api/model/entity"
	proto "zaplio/shared/proto/pb"
	"whatsapp-api/util"
)

const (
	deviceCacheKeyPrefix = "device:%s"
	deviceCacheTTL       = 5 * time.Minute
	grpcCallTimeout      = 30 * time.Second
)

func strVal(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func (s *service) getDevice(ctx context.Context, accountID string) (*entity.Account, error) {
	key := fmt.Sprintf(deviceCacheKeyPrefix, accountID)

	if b, err := s.redis.Get(ctx, key).Bytes(); err == nil {
		var cached entity.Account
		if json.Unmarshal(b, &cached) == nil {
			return &cached, nil
		}
	}

	device, err := s.repo.FindByAccountID(ctx, accountID)
	if err != nil {
		return nil, err
	}

	if b, err := json.Marshal(device); err == nil {
		s.redis.Set(ctx, key, b, deviceCacheTTL)
	}
	return device, nil
}

// requireConnected returns ErrDeviceDisconnected when the device is not in a
// "connected" state. Only "connected" devices can send/receive messages.
func (s *service) requireConnected(ctx context.Context, device *entity.Account) error {
	const connected = "connected"
	if device.ConnectStatus != connected {
		s.logger.Errorfctx(provider.AppLog, ctx, false,
			"device %s is not connected (status=%s)", device.AccountID, device.ConnectStatus)
		return ErrDeviceDisconnected
	}
	return nil
}

func (s *service) PushMessage(ctx context.Context, msg *model.MessageRequest) (*model.MessageResponse, error) {

	if msg.AccountID == "" {
		return nil, ErrAccountIDEmpty
	}
	if msg.To == "" {
		return nil, ErrToEmpty
	}
	if msg.Type == "" {
		return nil, ErrTypeEmpty
	}

	if msg.Image != nil {
		if msg.Image.Url == "" {
			return nil, ErrImageUrlEmpty
		}
		if msg.Image.Caption == "" {
			return nil, ErrImageCaptionEmpty
		}
		if msg.Image.Mimetype == "" {
			return nil, ErrImageMimetypeEmpty
		}
	}
	if msg.Video != nil {
		if msg.Video.Url == "" {
			return nil, ErrVideoUrlEmpty
		}
		if msg.Video.Caption == "" {
			return nil, ErrVideoCaptionEmpty
		}
		if msg.Video.Mimetype == "" {
			return nil, ErrVideoMimetypeEmpty
		}
	}
	if msg.Document != nil {
		if msg.Document.Url == "" {
			return nil, ErrDocumentUrlEmpty
		}
		if msg.Document.Filename == "" {
			return nil, ErrDocumentFilenameEmpty
		}
		if msg.Document.Mimetype == "" {
			return nil, ErrDocumentMimetypeEmpty
		}
		if msg.Document.Title == "" {
			return nil, ErrDocumentTitleEmpty
		}
	}
	if msg.Audio != nil {
		if msg.Audio.Url == "" {
			return nil, ErrAudioUrlEmpty
		}
		if msg.Audio.MimeType == "" {
			return nil, ErrAudioMimetypeEmpty
		}
	}
	if msg.Location != nil {
		if msg.Location.Latitude == 0 {
			return nil, ErrLocationLatitudeEmpty
		}
		if msg.Location.Longitude == 0 {
			return nil, ErrLocationLongitudeEmpty
		}
		if msg.Location.Name == "" {
			return nil, ErrLocationNameEmpty
		}
		if msg.Location.Address == "" {
			return nil, ErrLocationAddressEmpty
		}
	}

	s.logger.Infofctx(provider.AppLog, ctx, "PushMessage service: account_id=%s, to=%s, type=%s", msg.AccountID, msg.To, msg.Type)

	device, err := s.getDevice(ctx, msg.AccountID)
	if err != nil {
		if err == repository.ErrDeviceNotFound {
			return nil, ErrDeviceNotFound
		}
		return nil, err
	}
	if err := s.requireConnected(ctx, device); err != nil {
		return nil, err
	}

	callCtx, cancel := context.WithTimeout(ctx, grpcCallTimeout)
	defer cancel()

	message, err := s.grpc.SendMessage(callCtx, &proto.MessagePayload{
		SenderJid: strVal(device.SenderJID),
		To:        util.EnsureWhatsAppJID(msg.To),
		Type:      msg.Type,
		Text:      msg.Text,
		Image:     msg.Image,
		Video:     msg.Video,
		Document:  msg.Document,
		Audio:     msg.Audio,
		Location:  msg.Location,
	})
	if err != nil {
		return nil, err
	}

	return &model.MessageResponse{
		Message: model.Message{
			ID: message.Id,
		},
	}, nil
}

func (s *service) GetContacts(ctx context.Context, deviceID string) (*model.Contacts, error) {

	if deviceID == "" {
		return nil, ErrAccountIDEmpty
	}

	s.logger.Infofctx(provider.AppLog, ctx, "GetContacts service: device_id=%s", deviceID)

	device, err := s.getDevice(ctx, deviceID)
	if err != nil {
		if err == repository.ErrDeviceNotFound {
			return nil, ErrDeviceNotFound
		}
		return nil, err
	}
	if err := s.requireConnected(ctx, device); err != nil {
		return nil, err
	}

	callCtx, cancel := context.WithTimeout(ctx, grpcCallTimeout)
	defer cancel()

	contacts, err := s.grpc.GetClientContact(callCtx, &proto.ClientdataRequest{
		SenderJid: strVal(device.SenderJID),
	})
	if err != nil {
		return nil, err
	}

	var contactList []model.Contact
	for _, contact := range contacts.GetContacts() {
		phone := util.ExtractPhoneNumber(contact.Jid)
		contactList = append(contactList, model.Contact{
			Name:  contact.Short,
			Phone: phone,
			Short: contact.Name,
		})
	}

	return &model.Contacts{
		AccountId:     device.AccountID,
		AccountAlias:  strVal(device.AccountAlias),
		AccountName:   device.AccountName,
		ConnectStatus: device.ConnectStatus,
		Contacts:      contactList,
	}, nil
}

func (s *service) GetGroups(ctx context.Context, deviceID string) (*model.Groups, error) {

	if deviceID == "" {
		return nil, ErrAccountIDEmpty
	}

	s.logger.Infofctx(provider.AppLog, ctx, "GetGroups service: device_id=%s", deviceID)

	device, err := s.getDevice(ctx, deviceID)
	if err != nil {
		if err == repository.ErrDeviceNotFound {
			return nil, ErrDeviceNotFound
		}
		return nil, err
	}
	if err := s.requireConnected(ctx, device); err != nil {
		return nil, err
	}

	callCtx, cancel := context.WithTimeout(ctx, grpcCallTimeout)
	defer cancel()

	groups, err := s.grpc.GetClientGroup(callCtx, &proto.ClientdataRequest{
		SenderJid: strVal(device.SenderJID),
	})
	if err != nil {
		return nil, err
	}

	var groupList []model.Group
	for _, group := range groups.GetGroups() {
		groupList = append(groupList, model.Group{
			Name:  group.Name,
			Phone: util.ExtractPhoneNumber(group.Jid),
			Short: group.Short,
		})
	}

	return &model.Groups{
		AccountId:    device.AccountID,
		AccountAlias: strVal(device.AccountAlias),
		AccountName:  device.AccountName,
		Groups:       groupList,
	}, nil
}

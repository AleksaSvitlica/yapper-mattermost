package mattermost

import (
	"context"
	"fmt"

	"github.com/mattermost/mattermost/server/public/model"
)

type YapperClient struct {
	client *model.Client4
	channel *model.Channel
	user *model.User
}

func NewYapperClient(serverURL, token, botUsername string) (YapperClient, error) {
	mmClient := model.NewAPIv4Client(serverURL)
	mmClient.SetToken(token)

	botUser, _, err := mmClient.GetUserByUsername(context.Background(), botUsername, "")
	if err != nil {
		return YapperClient{}, err
	}
	if botUser == nil {
		return YapperClient{}, fmt.Errorf("unable to get user: %s", botUsername)
	}

	return YapperClient{client: mmClient, user: botUser}, nil
}

func (y *YapperClient) ConfigureForDirectMessage(targetUsername string) error {
	targetUser, _, err := y.client.GetUserByUsername(context.Background(), targetUsername, "")
	if err != nil {
		return err
	}
	if targetUser == nil {
		return fmt.Errorf("unable to get user: %s", targetUsername)
	}

	directMesssageChannel, _, err := y.client.CreateDirectChannel(context.Background(), y.user.Id, targetUser.Id)
	if err != nil {
		return err
	}

	y.channel = directMesssageChannel

	return nil
}

func (y *YapperClient) ConfigureForChannel(teamName, channelName string) error {
	channel, _, err := y.client.GetChannelByNameForTeamName(context.Background(), channelName, teamName, "")
	if err != nil {
		return err
	}
	if channel == nil {
		return fmt.Errorf("unable to get channel: %s", channelName)
	}

	y.channel = channel

	return nil
}

func (y *YapperClient) SendMessage(message string) error {
	if y.channel == nil {
		return fmt.Errorf("must configure for either channel or direct message before sending.")
	}

	post := &model.Post{}
	post.ChannelId = y.channel.Id
	post.Message = message
	if _, _, err := y.client.CreatePost(context.Background(), post); err != nil {
		return fmt.Errorf("error sending message: %w", err)
	}

	return nil
}

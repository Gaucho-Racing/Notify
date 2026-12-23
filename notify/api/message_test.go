package api

import (
	"reflect"
	"strings"
	"testing"

	"github.com/gaucho-racing/notify/notify/model"
)

func TestValidateSendRequestAddresses(t *testing.T) {
	email := &emailContent{Subject: "Code", Body: "123456"}
	sms := &smsContent{Body: "123456"}

	tests := []struct {
		name    string
		req     sendMessageRequest
		wantErr string
		want    model.MessageRecipients
	}{
		{
			name: "email addresses are normalized",
			req:  sendMessageRequest{Channel: model.ChannelEmail, Recipients: model.MessageRecipients{Emails: []string{" driver@example.com "}}, Email: email},
			want: model.MessageRecipients{EntityIDs: []string{}, GroupIDs: []string{}, Emails: []string{"driver@example.com"}, PhoneNumbers: []string{}},
		},
		{
			name: "phone numbers are normalized to E.164",
			req:  sendMessageRequest{Channel: model.ChannelSMS, Recipients: model.MessageRecipients{PhoneNumbers: []string{"+1 (805) 555-1234"}}, SMS: sms},
			want: model.MessageRecipients{EntityIDs: []string{}, GroupIDs: []string{}, Emails: []string{}, PhoneNumbers: []string{"+18055551234"}},
		},
		{
			name:    "display names are rejected",
			req:     sendMessageRequest{Channel: model.ChannelEmail, Recipients: model.MessageRecipients{Emails: []string{"Driver <driver@example.com>"}}, Email: email},
			wantErr: "not a valid email address",
		},
		{
			name:    "malformed emails are rejected",
			req:     sendMessageRequest{Channel: model.ChannelEmail, Recipients: model.MessageRecipients{Emails: []string{"not-an-email"}}, Email: email},
			wantErr: "not a valid email address",
		},
		{
			name:    "phone numbers need a country code",
			req:     sendMessageRequest{Channel: model.ChannelSMS, Recipients: model.MessageRecipients{PhoneNumbers: []string{"805-555-1234"}}, SMS: sms},
			wantErr: "E.164",
		},
		{
			name:    "emails require the email channel",
			req:     sendMessageRequest{Channel: model.ChannelSMS, Recipients: model.MessageRecipients{Emails: []string{"driver@example.com"}}, SMS: sms},
			wantErr: "recipients.emails requires channel EMAIL",
		},
		{
			name:    "phone numbers require the sms channel",
			req:     sendMessageRequest{Channel: model.ChannelEmail, Recipients: model.MessageRecipients{PhoneNumbers: []string{"+18055551234"}}, Email: email},
			wantErr: "recipients.phone_numbers requires channel SMS",
		},
		{
			name:    "addresses count toward the recipient limit",
			req:     sendMessageRequest{Channel: model.ChannelEmail, Recipients: model.MessageRecipients{Emails: make([]string, 1001)}, Email: email},
			wantErr: "at most",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validateSendRequest(tt.req)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want it to contain %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got.Recipients, tt.want) {
				t.Fatalf("recipients = %+v, want %+v", got.Recipients, tt.want)
			}
		})
	}
}

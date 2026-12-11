package users_service

import (
	"testing"
	"time"

	"golang-clean-server/internal/core/domain"
)

const testBotToken = "123:ABC"

const validFutureHash = "89ddd4cb2afce3381624441521db3c8c03ee83888f02ca2c91838f2f7565738a"

func TestVerifyTelegramAuth(t *testing.T) {
	valid := domain.TelegramAuthData{
		ID:        42,
		FirstName: "Ivan",
		Username:  "ivan",
		AuthDate:  9999999999,
		Hash:      validFutureHash,
	}

	tests := []struct {
		name    string
		data    domain.TelegramAuthData
		wantErr bool
	}{
		{name: "валидная подпись", data: valid},
		{name: "подменено имя", data: func() domain.TelegramAuthData {
			d := valid
			d.FirstName = "Petr"
			return d
		}(), wantErr: true},
		{name: "протухший auth_date", data: func() domain.TelegramAuthData {
			d := valid
			d.AuthDate = time.Now().Add(-10 * time.Minute).Unix()
			return d
		}(), wantErr: true},
		{name: "пустой hash", data: func() domain.TelegramAuthData {
			d := valid
			d.Hash = ""
			return d
		}(), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := verifyTelegramAuth(tt.data, testBotToken)
			if (err != nil) != tt.wantErr {
				t.Fatalf("verifyTelegramAuth() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

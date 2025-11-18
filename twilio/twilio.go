package twilio

import (
	"crypto/rand"
	"fmt"
	"log"
	"math/big"
	"os"

	"github.com/twilio/twilio-go"
	api "github.com/twilio/twilio-go/rest/api/v2010"
)

type TwilioService struct {
	client     *twilio.RestClient
	fromNumber string
	accountSID string
	authToken  string
}

type OTPService struct {
	*TwilioService
}

func NewTwilioService() (*TwilioService, error) {
	accountSID := os.Getenv("TWILIO_ACCOUNT_SID")
	authToken := os.Getenv("TWILIO_AUTH_TOKEN")
	fromNumber := os.Getenv("TWILIO_PHONE_NUMBER")

	if accountSID == "" || authToken == "" || fromNumber == "" {
		return nil, fmt.Errorf("missing Twilio credentials in environment variables")
	}

	client := twilio.NewRestClientWithParams(twilio.ClientParams{
		Username: accountSID,
		Password: authToken,
	})

	return &TwilioService{
		client:     client,
		fromNumber: fromNumber,
		accountSID: accountSID,
		authToken:  authToken,
	}, nil
}

func NewOTPService() (*OTPService, error) {
	twilioService, err := NewTwilioService()
	if err != nil {
		return nil, err
	}

	return &OTPService{
		TwilioService: twilioService,
	}, nil
}

// GenerateOTP generates a 6-digit OTP code
func (s *OTPService) GenerateOTP() (string, error) {
	max := big.NewInt(999999)
	min := big.NewInt(100000)

	n, err := rand.Int(rand.Reader, max.Sub(max, min).Add(max, big.NewInt(1)))
	if err != nil {
		return "", err
	}

	otp := n.Add(n, min).String()
	return otp, nil
}

// SendOTP sends an OTP code to the specified phone number
func (s *OTPService) SendOTP(toNumber, otpCode string) error {
	message := fmt.Sprintf("Your Context Alarm verification code is: %s. This code will expire in 10 minutes.", otpCode)

	params := &api.CreateMessageParams{}
	params.SetTo(toNumber)
	params.SetFrom(s.fromNumber)
	params.SetBody(message)

	resp, err := s.client.Api.CreateMessage(params)
	if err != nil {
		log.Printf("Error sending SMS: %v", err)
		return fmt.Errorf("failed to send SMS: %v", err)
	}

	log.Printf("SMS sent successfully. SID: %s", *resp.Sid)
	return nil
}

// ValidatePhoneNumber performs basic phone number validation
func (s *OTPService) ValidatePhoneNumber(phoneNumber string) error {
	if len(phoneNumber) < 10 {
		return fmt.Errorf("phone number too short")
	}

	if phoneNumber[0] != '+' {
		return fmt.Errorf("phone number must include country code with + prefix")
	}

	return nil
}

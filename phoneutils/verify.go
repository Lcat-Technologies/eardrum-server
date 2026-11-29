package phoneutils

import (
	pgerror "errors"
	"runtime/debug"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/Lcat-Technologies/eardrum-interfaces/errors"
	"github.com/Lcat-Technologies/eardrum-prefix/logs"
	openapi "github.com/twilio/twilio-go/rest/verify/v2"
)

// sends an OTP code to the phone number passed as an argument
func SendOtp(phone_number string) error {
	params := &openapi.CreateVerificationParams{}
	params.SetTo(phone_number)
	params.SetChannel("sms")

	resp, err := TwilioInstance.Client.VerifyV2.CreateVerification(TwilioInstance.VerifyServiceSid, params)

	if err != nil {
		log.Error().Str("phone_number", phone_number).Msg(err.Error())
		err1 := errors.New(errors.EAROtpDeliveryFailed, err)
		entry := err1.Log(phone_number, "", string(debug.Stack()))
		logs.Global.Add(entry)
		return err1
	} else {
		log.Info().Str("phone_number", phone_number).Str("verification_resource", *resp.Sid).Msg("Sent verification code")
		logs.NewEntry(string(debug.Stack()), "sent verification code", phone_number, "", "Info", "200", "200", time.Now().UTC())
	}
	return nil
}

// verifies the validity of an OTP code with regard to the phone number. Takes both the OTP and the phone number as arguments
func CheckOtp(phone_number string, code string) error {

	params := &openapi.CreateVerificationCheckParams{}
	params.SetTo(phone_number)
	params.SetCode(code)

	resp, err := TwilioInstance.Client.VerifyV2.CreateVerificationCheck(TwilioInstance.VerifyServiceSid, params)

	if err != nil {
		log.Error().Str("phone_number", phone_number).Str("code", code).Msg(err.Error())
		err1 := errors.New(errors.EAROtpVerificationSystemError, err)
		entry := err1.Log(phone_number, "", string(debug.Stack()))
		logs.Global.Add(entry)
		return err1
	} else if *resp.Status == "approved" {
		log.Info().Str("phone_number", phone_number).Str("code", code).Msg("Entered correct verification code!")
	} else {
		log.Info().Str("phone_number", phone_number).Str("code", code).Msg("Entered incorrect verification code!")
		err1 := errors.New(errors.EAROtpIncorrectCode, pgerror.New("entered incorrect code"))
		entry := err1.Log(phone_number, "", string(debug.Stack()))
		logs.Global.Add(entry)
		return err1
	}
	return nil
}

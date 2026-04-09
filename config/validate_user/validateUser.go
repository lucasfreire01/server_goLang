package validation

import (
	"encoding/json"
	"errors"

	"github.com/gin-gonic/gin/binding"
	enlocale "github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	en_translations "github.com/go-playground/validator/v10/translations/en"
	"github.com/lucasfreire01/server_goLang/config/restErr"
)
var(
	Validate = validator.New()
	TransL ut.Translator
)

func init (){
    if val, ok := binding.Validator.Engine().(*validator.Validate); ok {
        en := enlocale.New()
        uni := ut.New(en, en)
        TransL, _ = uni.GetTranslator("en")
        en_translations.RegisterDefaultTranslations(val, TransL)
    }
}

func ValidateUserError(
	validate_err error) *restErr.Resterr{
		var jsonErrs *json.UnmarshalTypeError
		var jsonValidationError validator.ValidationErrors
		if errors.As(validate_err, &jsonErrs){
			return restErr.NewBadRequest("Invalid field type")
		} else if errors.As(validate_err, &jsonValidationError){
			errorCause := []restErr.Causes{}
			for _, e := range validate_err.(validator.ValidationErrors){
				cause :=  restErr.Causes{
					Message: e.Translate(TransL),
					Field: e.Field(),
				}
				errorCause = append(errorCause, cause)
			}
			return restErr.NewBadRequestValidator("Some field are invalid", errorCause)
		}else{
			return restErr.NewBadRequest("Error trying to convert fields")
		}
	}

package authorization

import (
	"fmt"
	"yj/app/global/consts"
	"yj/app/global/variable"
	"yj/app/utils/response"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
	"github.com/spf13/cast"
)

type HeaderamsApi struct {
	Authorization string `header:"Authorization" binding:"required,min=20"`
	// Xxx string `header:"Xxx" binding:"required,min=20"`
	// UA string `header:"User-Agent" binding:"required,min=20"`
}

func secretApi() jwt.Keyfunc {
	//按照这样的规则解析
	return func(t *jwt.Token) (interface{}, error) {
		fmt.Println(variable.ConfigYml.GetString("Token.JwtTokenSignKey"))
		return []byte(variable.ConfigYml.GetString("Token.JwtTokenSignKey")), nil
	}
}

// CheckTokenAuth 检查token完整性、有效性中间件
func CheckTokenAuthApi() gin.HandlerFunc {
	return func(context *gin.Context) {

		// user_id := int64(2)
		// if user_id == 0 {
		// 	response.ErrorTokenAuthFail(context)
		// 	return
		// }
		// context.Set("user_id", user_id)
		// fmt.Println(user_id)
		// context.Next()

		headerParams := HeaderamsApi{}

		//  推荐使用 ShouldBindHeader 方式获取头参数
		if err := context.ShouldBindHeader(&headerParams); err != nil {
			fmt.Println(err)
			response.TokenErrorParam(context, consts.JwtTokenMustValid+err.Error())
			return
		}
		token := headerParams.Authorization
		if len(token) != 0 {
			tokn, errr := jwt.Parse(token, secretApi())
			fmt.Println(errr)
			if errr != nil {

				response.ErrorTokenAuthFail(context)

				return
			}

			claim, ok := tokn.Claims.(jwt.MapClaims)
			fmt.Println(ok)
			if !ok {
				response.ErrorTokenAuthFail(context)
				return
			} else {
				fmt.Println(claim["user_id"].(string))
				user_id := cast.ToInt64(claim["user_id"].(string))
				if user_id == 0 {
					response.ErrorTokenAuthFail(context)
					return
				}
				context.Set("user_id", user_id)
				fmt.Println(user_id)
				context.Next()
			}
		} else {
			response.ErrorTokenBaseInfo(context)
		}
	}
}

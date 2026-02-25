package tools

import (
	"fmt"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/dysmsapi"
)

func AliSMSCode(mobile string, code string) int {
	client, err := dysmsapi.NewClientWithAccessKey("cn-hangzhou", "xx", "xxx")
	request := dysmsapi.CreateSendSmsRequest()
	request.Scheme = "https"
	request.PhoneNumbers = mobile
	request.SignName = "江西数巨智成科技有限公司"
	request.TemplateCode = "xxx"
	request.TemplateParam = fmt.Sprintf("{code:%s}", code)
	response, err := client.SendSms(request)
	if err != nil {
		fmt.Print(err.Error())
	}
	fmt.Printf("ali sendmsg response code is %#v\n", response.BaseResponse.GetHttpStatus())
	return response.BaseResponse.GetHttpStatus()
}

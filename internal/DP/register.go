// domain primitive
package dp

type Caarier string

const (
	Mobile Caarier = "mobile" // 你帮我填一下,移动联通电信就行
)

type Phone struct {
	Number  int
	Caarier Caarier
}

type RegisterForm struct {
	PhoneNumber Phone
	Username    string
}

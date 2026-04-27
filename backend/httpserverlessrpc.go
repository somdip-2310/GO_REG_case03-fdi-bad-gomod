package backend

// 实现为可以任意指定当前支持的平台

type HttpSLRPC struct {
}

func HttpSLRPCNew() *HttpSLRPC {
	me := &HttpSLRPC{}
	return me
}

// todo
// how know method
// how know which node
// how know what request format
// how know how auth

func Call(apiname string) {

}

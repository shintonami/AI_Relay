package runtime

import "context"

const ClientHeader = "X-Relay-Client"

type clientClassKey struct{}

func RequestClass(value string) string {
	switch value {
	case "interactive", "background":
		return value
	default:
		return "standard"
	}
}

func WithClientClass(ctx context.Context, class string) context.Context {
	return context.WithValue(ctx, clientClassKey{}, class)
}

func ClientClass(ctx context.Context) string {
	class, _ := ctx.Value(clientClassKey{}).(string)
	return RequestClass(class)
}

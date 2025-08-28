# build

CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o bark-pusher .

# 部署

同时上传bark-pusher和bark.db
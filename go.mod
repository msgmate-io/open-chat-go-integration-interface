module git.msgmate.io/open-chat/open-chat-go-integration-interface

go 1.25.10

require gorm.io/gorm v1.25.12

require (
	git.msgmate.io/open-chat/open-chat-go-tool-interface v0.0.0
	github.com/urfave/cli/v3 v3.11.0
)

replace git.msgmate.io/open-chat/open-chat-go-tool-interface => ../go_tool_interface

require (
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	golang.org/x/text v0.14.0 // indirect
)

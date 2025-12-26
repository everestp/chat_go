package api

import (
	model "chat/internal/models"
	"chat/internal/store"
	"chat/internal/ws"
	"net/http"

	"github.com/gorilla/websocket"
	"github.com/labstack/echo"
)





var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request ) bool{return true},


}

func RegisterRoutes(e *echo.Echo , hub *ws.Hub ){
	e.GET("/", func(ctx echo.Context) error {
		return ctx.File("web/index.html")
	})

	e.GET("/ws", func(ctx echo.Context) error {
		userID := ctx.QueryParam("user_id")
		conn , err := upgrader.Upgrade(ctx.Response(), ctx.Request(),  nil)
		if err != nil {
			return err
		}
		client := &ws.Client{
			ID: userID,
			Conn: conn,
			Send: make(chan ws.OutboundMessage),
			Hub: hub,
		}
		hub.Register <-client
		go client.ReadPump()
		go client.WritePump()
		return nil
	})
	e.GET("/message/:user_id", func(ctx echo.Context) error {
		userID := ctx.Param("user_id")
		var msgs []model.Message
		store.DB.Where("sender_id=? OR receiver_id=?",userID,userID ).Order("created_at_asc").Find(&msgs)
		return ctx.JSON(http.StatusOK, msgs)
	})
}
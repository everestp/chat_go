package ws


type Hub struct{
	Client map[*Client]bool
	BroadCast chan OutboundMessage
	Register chan *Client
	Unregister chan *Client


}


func NewHub() *Hub {
	return &Hub{
		Client: make(map[*Client]bool),
		BroadCast: make(chan OutboundMessage),
		Register: make(chan *Client),
		Unregister: make(chan *Client),
	}
}

func (h *Hub) Run(){
	for {
		select{
		case client := <-h.Register:
			h.Client[client]=true
		case client := <-h.Unregister:
			if _ ,ok :=h.Client[client];ok{
				delete(h.Client, client)
				close(client.Send)
			}
		case msg := <- h.BroadCast:
			for client := range h.Client{
				if client.ID == msg.ReceiverID || client.ID == msg.SenderID{
					client.Send <-msg
				}
			}
		}
	}
}







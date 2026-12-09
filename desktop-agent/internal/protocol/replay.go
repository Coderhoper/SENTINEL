package protocol
import ("errors";"sync")
type ReplayGuard struct{mu sync.Mutex;seen map[string]struct{};order []string;limit int}
func NewReplayGuard(limit int)*ReplayGuard{if limit<1{limit=2048};return &ReplayGuard{seen:make(map[string]struct{}),limit:limit}}
func(g *ReplayGuard)Accept(nonce string)error{if nonce==""{return errors.New("empty command nonce")};g.mu.Lock();defer g.mu.Unlock();if _,ok:=g.seen[nonce];ok{return errors.New("replayed command nonce")};g.seen[nonce]=struct{}{};g.order=append(g.order,nonce);if len(g.order)>g.limit{old:=g.order[0];g.order=g.order[1:];delete(g.seen,old)};return nil}

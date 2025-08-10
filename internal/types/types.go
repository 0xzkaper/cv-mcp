package types

type Wallet struct {
    Address string `json:"address"`
}

type Balance struct {
    Address string  `json:"address"`
    Amount  float64 `json:"amount"`
}

type NFT struct {
    ID     string `json:"id"`
    Owner  string `json:"owner"`
    Token  string `json:"token"`
    Type   string `json:"type"` // "ERC721" or "ERC1155"
}
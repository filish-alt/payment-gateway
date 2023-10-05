package token

//
// import (
// "crypto/rsa"
// "fmt"
// "paymentgateway/platform"
// "strings"
//
// "dev.azure.com/2f-capital/go-packages/logit.git"
// "github.com/golang-jwt/jwt/v4"
// )
//
// type Jwt struct {
// logger    logit.Logger
// publicKey *rsa.PublicKey
// }
//
// func JwtInit(logger logit.Logger, publicKey *rsa.PublicKey) platform.Token {
// return &Jwt{
// logger:    logger,
// publicKey: publicKey,
// }
// }
//
// func (j *Jwt) VerifyToken(signingMethod jwt.SigningMethod, token string) (bool, *jwt.RegisteredClaims) {
// claims := &jwt.RegisteredClaims{}
// segments := strings.Split(token, ".")
// if len(segments) < 3 {
// return false, claims
// }
// err := signingMethod.Verify(strings.Join(segments[:2], "."), segments[2], j.publicKey)
// if err != nil {
// return false, claims
// }
//
// if _, err = jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (interface{}, error) {
// if _, ok := t.Method.(*jwt.SigningMethodRSAPSS); !ok {
// return nil, fmt.Errorf("unexpected signing method %v", t.Header["alg"])
// }
// return j.publicKey, nil
// }); err != nil {
// return false, claims
// }
//
// return true, claims
// }
//

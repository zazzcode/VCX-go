package labtls

import "crypto/tls"

// ServerConfig is a listener's settings, the hardened value of service-communication section 3 and the hardened
// counterpart its row of the port map names: TLS 1.3 at the least; every caller gives a certificate the run's authority
// signed; no cipher or curve is chosen by hand. Which names a caller's certificate may carry is not the listener's to
// say: rpcauth.CallerName reads the verified name against the method's callers.
func ServerConfig(material *Material) *tls.Config {
	return &tls.Config{
		MinVersion:   tls.VersionTLS13,
		Certificates: []tls.Certificate{material.certificate()},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    pool(material.Authority),
	}
}

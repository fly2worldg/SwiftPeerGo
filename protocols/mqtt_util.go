package protocols

import (
	"flag"
	"log"
)

var (
	Host     = flag.String("host", "64.64.254.163", "server hostname or IP")
	Port     = flag.Int("port", 1883, "server port")
	Action   = flag.String("action", "pubsub", "pub/sub/pubsub action")
	Protocol = flag.String("protocol", "mqtt", "mqtt/mqtts/ws/wss")
	Topic    = flag.String("topic", "testtopic", "publish/subscribe topic")
	//Username = flag.String("username", "emqx", "username")
	//Password = flag.String("password", "public", "password")
	//Qos      = flag.Int("qos", 0, "MQTT QOS")
	//Tls      = flag.Bool("tls", false, "Enable TLS/SSL")
	//CaCert   = flag.String("cacert", "./broker.emqx.io-ca.crt", "tls cacert")
)

func StartMqttClient() {
	flag.Parse()
	config := Config{Host: *Host, Port: *Port, Action: *Action, Topic: *Topic}
	//config := Config{Host: *Host, Port: *Port, Action: *Action, Topic: *Topic, Username: *Username, Password: *Password, Qos: *Qos, Tls: *Tls, CaCert: *CaCert}
	protocol := *Protocol
	switch protocol {
	case "mqtt":
		MQTTConnection(config)
	case "ws":
		WSConnection(config)
	default:
		log.Fatalf("Unsupported protocol: %s", protocol)
	}
}

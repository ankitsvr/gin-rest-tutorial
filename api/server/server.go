package server

import (
	"github.com/ankitsvr/gin-rest-tutorial/configs"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

type Server struct {
	l      zerolog.Logger
	router *gin.Engine
	config *configs.Config
}

func NewServer(l zerolog.Logger, router *gin.Engine, config *configs.Config) *Server {
	return &Server{l: l, router: router, config: config}
}

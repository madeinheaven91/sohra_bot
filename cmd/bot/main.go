package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/madeinheaven91/sohra_bot/common/config"
	"github.com/madeinheaven91/sohra_bot/common/dict"
	"github.com/madeinheaven91/sohra_bot/internal/dao"
	"github.com/madeinheaven91/sohra_bot/internal/entities"
	"github.com/madeinheaven91/sohra_bot/internal/handlers"
	"github.com/madeinheaven91/sohra_bot/internal/usecases"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	config.Init()
	dict.Init(config.Cfg)

	db, err := gorm.Open(postgres.Open(config.Cfg.Bot.DBUrl), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to database: %s\n", err)
	}

	db.AutoMigrate(&entities.Meme{})

	memeDAO := dao.NewMemeDAO(db)
	memeUsecase := usecases.NewMemeUsecase(memeDAO)
	dmHandler := handlers.NewDMMemeHandler(memeUsecase)
	inlineHandler := handlers.NewInlineHandler(memeUsecase)
	saveCallbackHandler := handlers.NewSaveCallbackHandler(memeUsecase)
	listHandler := handlers.NewListHandler(memeUsecase)

	// groupHandler is set after GetMe; it is always non-nil before b.Start dispatches anything.
	var groupHandler *handlers.GroupMemeHandler

	opts := []bot.Option{
		bot.WithDefaultHandler(func(ctx context.Context, b *bot.Bot, update *models.Update) {
			inlineHandler.Handle(ctx, b, update)
			groupHandler.Handle(ctx, b, update)
			listHandler.HandleText(ctx, b, update)
			dmHandler.Handle(ctx, b, update)
		}),
	}

	b, err := bot.New(config.Cfg.Bot.BotToken, opts...)
	if err != nil {
		log.Fatalf("failed to create bot: %s\n", err)
	}

	me, err := b.GetMe(context.Background())
	if err != nil {
		log.Fatalf("failed to get bot info: %s\n", err)
	}
	groupHandler = handlers.NewGroupMemeHandler(memeUsecase, me.Username)

	b.RegisterHandler(bot.HandlerTypeMessageText, "/start", bot.MatchTypeExact, handlers.HandleStart)
	b.RegisterHandler(bot.HandlerTypeMessageText, dict.G("en", dict.KbHelp), bot.MatchTypeExact, handlers.HandleShowHelp)
	b.RegisterHandler(bot.HandlerTypeMessageText, dict.G("ru", dict.KbHelp), bot.MatchTypeExact, handlers.HandleShowHelp)
	b.RegisterHandler(bot.HandlerTypeMessageText, dict.G("en", dict.KbMyMemes), bot.MatchTypeExact, listHandler.HandleShowList)
	b.RegisterHandler(bot.HandlerTypeMessageText, dict.G("ru", dict.KbMyMemes), bot.MatchTypeExact, listHandler.HandleShowList)
	b.RegisterHandler(bot.HandlerTypeCallbackQueryData, handlers.ListPagePrefix, bot.MatchTypePrefix, listHandler.HandlePageCallback)
	b.RegisterHandler(bot.HandlerTypeCallbackQueryData, handlers.ListViewPrefix, bot.MatchTypePrefix, listHandler.HandleViewCallback)
	b.RegisterHandler(bot.HandlerTypeCallbackQueryData, handlers.ListBackPrefix, bot.MatchTypePrefix, listHandler.HandleBackCallback)
	b.RegisterHandler(bot.HandlerTypeCallbackQueryData, handlers.ListDeletePrefix, bot.MatchTypeExact, listHandler.HandleDeleteCallback)
	b.RegisterHandler(bot.HandlerTypeCallbackQueryData, handlers.ListDeleteMemePrefix, bot.MatchTypePrefix, listHandler.HandleDeleteMemeCallback)
	b.RegisterHandler(bot.HandlerTypeCallbackQueryData, handlers.ListEditPrefix, bot.MatchTypePrefix, listHandler.HandleEditCallback)
	b.RegisterHandler(bot.HandlerTypeCallbackQueryData, handlers.SaveCallbackPrefix, bot.MatchTypePrefix, saveCallbackHandler.Handle)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer func() {
		log.Println("Received interrupt signal, shutting down")
		cancel()
	}()

	log.Println("Starting bot")
	b.Start(ctx)
}

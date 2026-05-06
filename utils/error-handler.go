package utils

func Must(err error, msg string) {
	if err != nil {
		Log.Fatal().Err(err).Msg(msg)
	}
}

package main

import (
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/bootdotdev/learn-file-storage-s3-golang-starter/internal/auth"
	"github.com/google/uuid"
)

func getThumbnailFromForm(r *http.Request) (data []byte, mediaType string, err error) {
	const MaxMemory = 10 << 20
	err = r.ParseMultipartForm(MaxMemory)
	if err != nil {
		return nil, "", err
	}

	file, fileHeader, err := r.FormFile("thumbnail")
	if err != nil {
		return nil, "", err
	}
	defer file.Close()

	mediaType = fileHeader.Header.Get("Content-Type")

	fileData, err := io.ReadAll(file)
	if err != nil {
		return nil, "", err
	}
	return fileData, mediaType, nil
}

func (cfg *apiConfig) handlerUploadThumbnail(w http.ResponseWriter, r *http.Request) {
	videoIDString := r.PathValue("videoID")
	videoID, err := uuid.Parse(videoIDString)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID", err)
		return
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't find JWT", err)
		return
	}

	userID, err := auth.ValidateJWT(token, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't validate JWT", err)
		return
	}

	fmt.Println("uploading thumbnail for video", videoID, "by user", userID)

	// TODO: implement the upload here

	video, err := cfg.db.GetVideo(videoID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "couldn't acess video with brought id", err)
		return
	}
	if video.UserID != userID {
		respondWithError(w, http.StatusUnauthorized, "you don't own the video", err)
		return
	}

	data, mediaType, err := getThumbnailFromForm(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Error getting the thumbnail", err)
		return
	}

	// url := "http://localhost:" + cfg.port + "/api/thumbnails/" + videoID.String()
	url := dataURL
	video.ThumbnailURL = &url

	cfg.db.UpdateVideo(video)

	respondWithJSON(w, http.StatusOK, video)
}

package main

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/bootdotdev/learn-file-storage-s3-golang-starter/internal/auth"
	"github.com/google/uuid"
)

func getThumbnailFromForm(r *http.Request) (data multipart.File, extension string, err error) {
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

	contentType := fileHeader.Header.Get("Content-Type")

	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return nil, "", err
	}

	prefix := "image/"
	if !strings.HasPrefix(mediaType, prefix) {
		return nil, "", errors.New("thumbnail is not an image")
	}
	extension = strings.TrimPrefix(mediaType, prefix)

	return file, extension, nil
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

	file, extension, err := getThumbnailFromForm(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Error getting the thumbnail", err)
		return
	}

	randomData := make([]byte, 32)
	_, err = rand.Read(randomData[:])
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Internal server error", err)
		return
	}
	fileName := base64.RawURLEncoding.EncodeToString(randomData)

	path := filepath.Join(cfg.assetsRoot, fileName+"."+extension)

	thumbnail, err := os.Create(path)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error storing thumbnail", err)
		return
	}
	defer thumbnail.Close()
	_, err = io.Copy(thumbnail, file)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error storing thumbnail", err)
		return
	}

	url := "http://localhost:" + cfg.port + "/" + path
	video.ThumbnailURL = &url
	cfg.db.UpdateVideo(video)

	respondWithJSON(w, http.StatusOK, video)
}

package route

func (r *RouteConfig) SetupPhotoRoute() {
	photoRoutes := r.App.Group("/api/photo")
	photoRoutes.Get("/", r.PhotoController.GetPhotoFile)
	photoRoutes.Get("/download/:photoId", r.AuthMiddleware, r.CreatorMiddleware, r.PhotoController.DownloadOriginal)
}

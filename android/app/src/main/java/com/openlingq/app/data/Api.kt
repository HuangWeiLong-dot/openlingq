package com.openlingq.app.data

import okhttp3.MediaType.Companion.toMediaType
import okhttp3.MultipartBody
import okhttp3.OkHttpClient
import okhttp3.RequestBody
import retrofit2.Response
import retrofit2.Retrofit
import retrofit2.converter.kotlinx.serialization.asConverterFactory
import retrofit2.http.Body
import retrofit2.http.DELETE
import retrofit2.http.GET
import retrofit2.http.Multipart
import retrofit2.http.PATCH
import retrofit2.http.POST
import retrofit2.http.PUT
import retrofit2.http.Part
import retrofit2.http.Path
import retrofit2.http.Query

/** The OpenLingQ app API, described in web/api/openapi.yaml. */
interface Api {
    @GET("instance")
    suspend fun instance(): Instance

    @POST("sessions")
    suspend fun signIn(@Body credentials: Credentials): SignedIn

    @POST("sessions/social")
    suspend fun signInWithCode(@Body code: SocialCode): SignedIn

    @DELETE("sessions/current")
    suspend fun signOut(): Response<Unit>

    @GET("profile")
    suspend fun profile(): Profile

    @PUT("profile/study-language")
    suspend fun setStudyLanguage(@Body language: StudyLanguage): User

    @GET("dashboard")
    suspend fun dashboard(): Dashboard

    @GET("lessons")
    suspend fun library(): Library

    @POST("lessons")
    suspend fun createLesson(@Body lesson: NewLesson): Lesson

    @GET("lessons/{id}")
    suspend fun reader(@Path("id") id: Long): Reader

    @PATCH("lessons/{id}")
    suspend fun renameLesson(@Path("id") id: Long, @Body title: LessonTitle): Lesson

    @DELETE("lessons/{id}")
    suspend fun deleteLesson(@Path("id") id: Long): Response<Unit>

    @POST("lessons/{id}/completion")
    suspend fun complete(@Path("id") id: Long, @Body completion: Completion): Completed

    @POST("imports/articles")
    suspend fun importArticle(@Body link: LinkImport): Lesson

    @POST("imports/videos")
    suspend fun importVideo(@Body link: LinkImport): Lesson

    /** A recording; with [transcript] (a JSON array of [TimedWord]) the lesson is ready at once. */
    @Multipart
    @POST("imports/audio")
    suspend fun importAudio(
        @Part audio: MultipartBody.Part,
        @Part("language") language: RequestBody,
        @Part("title") title: RequestBody,
        @Part("transcript") transcript: RequestBody?,
    ): Lesson

    @GET("courses/{id}")
    suspend fun course(@Path("id") id: Long): CourseDetail

    @DELETE("courses/{id}")
    suspend fun deleteCourse(@Path("id") id: Long): Response<Unit>

    @GET("terms")
    suspend fun terms(
        @Query("status") status: String?,
        @Query("search") search: String?,
        @Query("page") page: Int,
    ): TermPage

    @POST("terms")
    suspend fun saveTerm(@Body term: SaveTerm): TermView

    @DELETE("terms/{id}")
    suspend fun deleteTerm(@Path("id") id: Long): Response<Unit>

    @GET("lookup")
    suspend fun lookup(@Query("language") language: String, @Query("word") word: String, @Query("lemma") lemma: String? = null): Entry

    @GET("reviews")
    suspend fun reviews(): Cards

    @POST("reviews")
    suspend fun answer(@Body answer: Answer): Term

    @POST("sentences")
    suspend fun mine(@Body sentence: MineSentence): Mined

    @DELETE("sentences/{id}")
    suspend fun deleteSentence(@Path("id") id: Long): Response<Unit>

    @GET("guided")
    suspend fun guided(): Catalogue

    @GET("guided/courses/{slug}")
    suspend fun guidedCourse(@Path("slug") slug: String): CoursePath

    @POST("guided/attempts")
    suspend fun startAttempt(@Body start: StartAttempt): Attempt

    @GET("guided/attempts/{id}")
    suspend fun attempt(@Path("id") id: Long): AttemptProgress

    @POST("guided/attempts/{id}/answers")
    suspend fun answerExercise(@Path("id") id: Long, @Body answer: GuidedAnswer): AnswerResult

    @POST("guided/attempts/{id}/completion")
    suspend fun completeAttempt(@Path("id") id: Long, @Body completion: CompletionBody): AttemptResult

    @POST("guided/units/{id}/reading")
    suspend fun openReading(@Path("id") unitId: Long): Lesson

    @GET("guided/stats")
    suspend fun studyStats(): StudyStats

    @PUT("guided/goal")
    suspend fun setDailyGoal(@Body goal: DailyGoal): StudyStats

    companion object {
        fun create(server: String, client: OkHttpClient): Api = Retrofit.Builder()
            .baseUrl(ServerAddress.apiBase(server))
            .client(client)
            .addConverterFactory(ApiJson.asConverterFactory("application/json".toMediaType()))
            .build()
            .create(Api::class.java)
    }
}

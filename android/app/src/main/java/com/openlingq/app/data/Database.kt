package com.openlingq.app.data

import android.content.Context
import androidx.room.Dao
import androidx.room.Database
import androidx.room.Entity
import androidx.room.Insert
import androidx.room.PrimaryKey
import androidx.room.Query
import androidx.room.Room
import androidx.room.RoomDatabase
import androidx.room.Upsert
import kotlinx.coroutines.flow.Flow

/** A response kept for offline use, as the JSON the server sent. */
@Entity(tableName = "cache")
data class CacheEntry(@PrimaryKey val key: String, val json: String, val updatedAt: Long)

/** A write made while offline, replayed in order once the network is back. */
@Entity(tableName = "outbox")
data class PendingWrite(
    @PrimaryKey(autoGenerate = true) val id: Long = 0,
    val method: String,
    val path: String,
    val body: String?,
    val createdAt: Long = System.currentTimeMillis(),
)

@Dao
interface CacheDao {
    @Query("SELECT * FROM cache WHERE `key` = :key")
    suspend fun get(key: String): CacheEntry?

    @Upsert
    suspend fun put(entry: CacheEntry)

    @Query("DELETE FROM cache WHERE `key` = :key")
    suspend fun remove(key: String)

    @Query("DELETE FROM cache")
    suspend fun clear()
}

@Dao
interface OutboxDao {
    @Insert
    suspend fun add(write: PendingWrite): Long

    @Query("SELECT * FROM outbox ORDER BY id LIMIT 1")
    suspend fun first(): PendingWrite?

    @Query("DELETE FROM outbox WHERE id = :id")
    suspend fun remove(id: Long)

    @Query("SELECT COUNT(*) FROM outbox")
    suspend fun size(): Int

    @Query("SELECT COUNT(*) FROM outbox")
    fun count(): Flow<Int>

    @Query("DELETE FROM outbox")
    suspend fun clear()
}

@Database(entities = [CacheEntry::class, PendingWrite::class], version = 1, exportSchema = false)
abstract class AppDatabase : RoomDatabase() {
    abstract fun cache(): CacheDao
    abstract fun outbox(): OutboxDao

    companion object {
        fun open(context: Context): AppDatabase =
            Room.databaseBuilder(context, AppDatabase::class.java, "openlingq.db").build()
    }
}

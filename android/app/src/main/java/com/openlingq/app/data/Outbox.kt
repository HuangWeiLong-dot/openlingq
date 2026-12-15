package com.openlingq.app.data

import android.content.Context
import androidx.work.BackoffPolicy
import androidx.work.Constraints
import androidx.work.CoroutineWorker
import androidx.work.ExistingWorkPolicy
import androidx.work.NetworkType
import androidx.work.OneTimeWorkRequestBuilder
import androidx.work.WorkManager
import androidx.work.WorkerParameters
import com.openlingq.app.OpenLingQApp
import java.util.concurrent.TimeUnit
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock

/** What became of one replayed write. */
enum class Delivery {
    Delivered,

    /** The server refused it for good (say, the lesson is gone): drop it rather than block the queue. */
    Rejected,

    /** Offline, or the server is struggling: keep it and everything after it for later. */
    Retry;

    companion object {
        fun of(code: Int): Delivery = when {
            code in 200..299 -> Delivered
            code == 401 || code == 408 || code == 429 || code >= 500 -> Retry
            else -> Rejected
        }
    }
}

/** Writes waiting for the network, sent strictly in the order they were made. */
class Outbox(private val dao: OutboxDao, private val send: suspend (PendingWrite) -> Delivery) {
    private val mutex = Mutex()

    val pending: Flow<Int> = dao.count()

    suspend fun add(method: String, path: String, body: String?) {
        dao.add(PendingWrite(method = method, path = path, body = body))
    }

    suspend fun isEmpty() = dao.size() == 0

    /** Sends what it can; true once the queue is empty. */
    suspend fun flush(): Boolean = mutex.withLock {
        var next = dao.first()
        while (next != null) {
            if (send(next) == Delivery.Retry) return@withLock false
            dao.remove(next.id)
            next = dao.first()
        }
        true
    }

    suspend fun clear() = mutex.withLock { dao.clear() }
}

class OutboxWorker(context: Context, params: WorkerParameters) : CoroutineWorker(context, params) {
    override suspend fun doWork(): Result {
        val container = (applicationContext as OpenLingQApp).container
        return if (container.outbox.flush()) Result.success() else Result.retry()
    }

    companion object {
        fun schedule(context: Context) {
            val request = OneTimeWorkRequestBuilder<OutboxWorker>()
                .setConstraints(Constraints.Builder().setRequiredNetworkType(NetworkType.CONNECTED).build())
                .setBackoffCriteria(BackoffPolicy.EXPONENTIAL, 30, TimeUnit.SECONDS)
                .build()
            WorkManager.getInstance(context).enqueueUniqueWork("outbox", ExistingWorkPolicy.REPLACE, request)
        }
    }
}

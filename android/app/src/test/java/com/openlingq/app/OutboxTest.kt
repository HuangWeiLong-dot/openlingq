package com.openlingq.app

import com.openlingq.app.data.Delivery
import com.openlingq.app.data.Outbox
import com.openlingq.app.data.OutboxDao
import com.openlingq.app.data.PendingWrite
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

private class MemoryOutbox : OutboxDao {
    private var nextId = 1L
    val writes = mutableListOf<PendingWrite>()
    private val counter = MutableStateFlow(0)

    override suspend fun add(write: PendingWrite): Long {
        val id = nextId++
        writes += write.copy(id = id)
        counter.value = writes.size
        return id
    }

    override suspend fun first() = writes.minByOrNull { it.id }

    override suspend fun remove(id: Long) {
        writes.removeAll { it.id == id }
        counter.value = writes.size
    }

    override suspend fun size() = writes.size
    override fun count(): Flow<Int> = counter
    override suspend fun clear() = writes.clear()
}

class OutboxTest {
    @Test
    fun sendsWritesInTheOrderTheyWereMade() = runTest {
        val dao = MemoryOutbox()
        val sent = mutableListOf<String>()
        val outbox = Outbox(dao) { write ->
            sent += write.body!!
            Delivery.Delivered
        }
        listOf("a", "b", "c").forEach { outbox.add("POST", "terms", it) }

        assertTrue(outbox.flush())
        assertEquals(listOf("a", "b", "c"), sent)
        assertTrue(outbox.isEmpty())
    }

    @Test
    fun stopsAtTheFirstWriteThatCantBeSentAndResumesFromIt() = runTest {
        val dao = MemoryOutbox()
        val sent = mutableListOf<String>()
        var online = false
        val outbox = Outbox(dao) { write ->
            if (!online && write.body == "b") return@Outbox Delivery.Retry
            sent += write.body!!
            Delivery.Delivered
        }
        listOf("a", "b", "c").forEach { outbox.add("POST", "reviews", it) }

        assertFalse(outbox.flush())
        assertEquals(listOf("a"), sent)
        assertEquals(listOf("b", "c"), dao.writes.map { it.body })

        online = true
        outbox.add("POST", "reviews", "d")
        assertTrue(outbox.flush())
        assertEquals(listOf("a", "b", "c", "d"), sent)
    }

    @Test
    fun dropsWritesTheServerRefusesForGood() = runTest {
        val dao = MemoryOutbox()
        val outbox = Outbox(dao) { write -> if (write.path == "lessons/9/completion") Delivery.Rejected else Delivery.Delivered }
        outbox.add("POST", "lessons/9/completion", "{}")
        outbox.add("POST", "terms", "{}")
        assertTrue(outbox.flush())
        assertTrue(outbox.isEmpty())
    }

    @Test
    fun classifiesResponses() {
        assertEquals(Delivery.Delivered, Delivery.of(200))
        assertEquals(Delivery.Delivered, Delivery.of(204))
        assertEquals(Delivery.Rejected, Delivery.of(404))
        assertEquals(Delivery.Rejected, Delivery.of(422))
        assertEquals(Delivery.Retry, Delivery.of(401))
        assertEquals(Delivery.Retry, Delivery.of(429))
        assertEquals(Delivery.Retry, Delivery.of(503))
    }
}

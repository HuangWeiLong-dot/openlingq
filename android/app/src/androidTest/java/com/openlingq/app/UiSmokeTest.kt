package com.openlingq.app

import androidx.compose.foundation.layout.width
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.test.assertIsEnabled
import androidx.compose.ui.test.click
import androidx.compose.ui.test.assertIsNotEnabled
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performTextInput
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.unit.dp
import androidx.test.ext.junit.runners.AndroidJUnit4
import com.openlingq.app.data.Sentence
import com.openlingq.app.data.TermStatus
import com.openlingq.app.data.TermView
import com.openlingq.app.reading.LessonText
import com.openlingq.app.reading.Selection
import com.openlingq.app.ui.reader.LessonBlock
import com.openlingq.app.ui.signin.ServerForm
import com.openlingq.app.ui.theme.OpenLingQTheme
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith

@RunWith(AndroidJUnit4::class)
class UiSmokeTest {
    @get:Rule
    val compose = createComposeRule()

    @Test
    fun serverFormContinuesOnceAnAddressIsTyped() {
        var submitted: String? = null
        compose.setContent {
            OpenLingQTheme {
                var address by remember { mutableStateOf("") }
                ServerForm(address, busy = false, error = null, onAddressChange = { address = it }, onContinue = { submitted = address })
            }
        }
        compose.onNodeWithText("Continue").assertIsNotEnabled()
        compose.onNodeWithTag("server").performTextInput("localhost:8000")
        compose.onNodeWithText("Continue").assertIsEnabled().performClick()
        assertEquals("localhost:8000", submitted)
    }

    @Test
    fun tappingAWordInTheReaderSelectsIt() {
        val lesson = LessonText(listOf(Sentence(1, 0, 0, "Hola mundo")), "es", spaceless = false)
        var selected: Selection? = null
        compose.setContent {
            OpenLingQTheme {
                LessonBlock(
                    block = lesson.blocks.single(),
                    lesson = lesson,
                    terms = mapOf("mundo" to TermView(1, "mundo", TermStatus.Learning)),
                    phrases = emptyList(),
                    selection = selected,
                    active = false,
                    language = "es",
                    rtl = false,
                    onSelect = { selection, _ -> selected = selection },
                    onExtend = {},
                    onPlay = null,
                    modifier = Modifier.width(320.dp),
                )
            }
        }
        compose.onNodeWithTag("block").performTouchInput { click(centerLeft.copy(x = 12f)) }
        compose.runOnIdle { assertEquals(Selection(0, 0, 0), selected) }
        assertEquals("hola", lesson.textOf(selected!!))
    }
}

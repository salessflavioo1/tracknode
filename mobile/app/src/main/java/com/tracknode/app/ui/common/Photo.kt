package com.tracknode.app.ui.common

import android.graphics.BitmapFactory
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.material3.Icon
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.produceState
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.unit.dp
import com.tracknode.app.ui.appContainer
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

/** O fundo claro da página pública: as fotos de produto costumam ter fundo branco. */
val PhotoBackground = Color(0xFFDFE5EE)

/** Foto do modelo, reduzida para caber em [maxPx]. Enquanto não chega, ou sem foto, fica o desenho no lugar. */
@Composable
fun ItemPhoto(photoId: String?, maxPx: Int, modifier: Modifier = Modifier) {
    val api = appContainer().api
    val image by produceState<ImageBitmap?>(null, photoId) {
        value = photoId?.let { api.photo(it) }?.let { withContext(Dispatchers.Default) { decode(it, maxPx) } }
    }
    Box(modifier.background(PhotoBackground), contentAlignment = Alignment.Center) {
        image?.let { Image(it, contentDescription = null, contentScale = ContentScale.Fit, modifier = Modifier.fillMaxSize()) }
            ?: Icon(AppIcons.Picture, null, Modifier.size(24.dp), tint = Color(0xFF475569))
    }
}

private fun decode(bytes: ByteArray, maxPx: Int): ImageBitmap? {
    val bounds = BitmapFactory.Options().apply { inJustDecodeBounds = true }
    BitmapFactory.decodeByteArray(bytes, 0, bytes.size, bounds)
    var sample = 1
    while (maxOf(bounds.outWidth, bounds.outHeight) / (sample * 2) >= maxPx) sample *= 2
    return BitmapFactory.decodeByteArray(bytes, 0, bytes.size, BitmapFactory.Options().apply { inSampleSize = sample })?.asImageBitmap()
}

package mygo_music.modules.playback

import android.app.*
import android.content.*
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.media.*
import android.media.session.*
import android.os.*
import dev.mygo.Native

fun makeControls(): Controls = Bridge

private data class Track(val name:String, val artist:String, val duration:Long, val position:Long, val playing:Boolean)

private object Bridge : Controls {
    private val main = Handler(Looper.getMainLooper())
    var send: (String, Long) -> Unit = { _, _ -> }
    var service: MusicService? = null
    var cover: Bitmap? = null
    override fun artwork(data: ByteArray) {
        main.post {
            cover = if (data.isEmpty()) null else BitmapFactory.decodeByteArray(data, 0, data.size)
            if (cover != null) service?.publish()
        }
    }
    var track = Track("", "", 0, 0, false)
    override fun bind(command: (String, Long) -> Unit) { main.post { send = command } }
    override fun update(title:String, artist:String, duration:Long, position:Long, playing:Boolean) {
        main.post {
            val start = playing && !track.playing
            track = Track(title, artist, duration, position, playing)
            val app = Native.context
            if (start) {
                try { app.startForegroundService(Intent(app, MusicService::class.java)) }
                catch (e: RuntimeException) {
                    android.util.Log.e("Music", "Cannot start playback service", e)
                    send("pause", 0)
                }
            } else service?.publish()
        }
    }
}

class MusicService : Service() {
    private lateinit var session: MediaSession
    private lateinit var audio: AudioManager
    private var focused = false
    private var resume = false
    private val focus = AudioFocusRequest.Builder(AudioManager.AUDIOFOCUS_GAIN)
        .setAudioAttributes(AudioAttributes.Builder().setUsage(AudioAttributes.USAGE_MEDIA).build())
        .setOnAudioFocusChangeListener { change ->
            when (change) {
                AudioManager.AUDIOFOCUS_GAIN -> if (resume) {
                    resume = false
                    Bridge.send("play", 0)
                }
                AudioManager.AUDIOFOCUS_LOSS, AudioManager.AUDIOFOCUS_LOSS_TRANSIENT -> {
                    resume = change == AudioManager.AUDIOFOCUS_LOSS_TRANSIENT && Bridge.track.playing
                    Bridge.send("pause", 0)
                    if (!resume) releaseFocus()
                }
            }
        }.build()
    private fun releaseFocus() {
        if (focused) audio.abandonAudioFocusRequest(focus)
        focused = false
    }
    private val noisy = object : BroadcastReceiver() {
        override fun onReceive(context:Context, intent:Intent) {
            resume = false
            Bridge.send("pause", 0)
        }
    }
    override fun onBind(intent:Intent): IBinder? = null
    override fun onCreate() {
        super.onCreate()
        audio = getSystemService(AudioManager::class.java)
        session = MediaSession(this, "MyGo Music")
        session.setCallback(object: MediaSession.Callback() {
            override fun onPlay() = Bridge.send("play", 0)
            override fun onPause() { resume = false; Bridge.send("pause", 0) }
            override fun onSkipToNext() = Bridge.send("next", 0)
            override fun onSkipToPrevious() = Bridge.send("prev", 0)
            override fun onSeekTo(pos:Long) = Bridge.send("seek", pos)
            override fun onStop() { onPause(); stopSelf() }
        })
        session.isActive = true
        val filter = IntentFilter(AudioManager.ACTION_AUDIO_BECOMING_NOISY)
        if (Build.VERSION.SDK_INT >= 33) registerReceiver(noisy, filter, RECEIVER_NOT_EXPORTED)
        else registerReceiver(noisy, filter)
        getSystemService(NotificationManager::class.java).createNotificationChannel(
            NotificationChannel("music", "MyGo Music", NotificationManager.IMPORTANCE_LOW))
        Bridge.service = this
    }
    override fun onStartCommand(intent:Intent?, flags:Int, startId:Int):Int {
        when (intent?.action) {
            "toggle" -> Bridge.send(if (Bridge.track.playing) "pause" else "play", 0)
            "prev", "next" -> Bridge.send(intent.action!!, 0)
        }
        publish()
        return START_NOT_STICKY
    }
    fun publish() {
        val t = Bridge.track
        session.setMetadata(MediaMetadata.Builder().apply {
            Bridge.cover?.let {
                putBitmap(MediaMetadata.METADATA_KEY_ALBUM_ART, it)
                putBitmap(MediaMetadata.METADATA_KEY_ART, it)
                putBitmap(MediaMetadata.METADATA_KEY_DISPLAY_ICON, it)
            }
        }.putString(MediaMetadata.METADATA_KEY_TITLE, t.name)
            .putString(MediaMetadata.METADATA_KEY_ARTIST, t.artist)
            .putLong(MediaMetadata.METADATA_KEY_DURATION, t.duration).build())
        session.setPlaybackState(PlaybackState.Builder().setActions(PlaybackState.ACTION_PLAY or
            PlaybackState.ACTION_PAUSE or PlaybackState.ACTION_PLAY_PAUSE or PlaybackState.ACTION_SEEK_TO or
            PlaybackState.ACTION_SKIP_TO_PREVIOUS or PlaybackState.ACTION_SKIP_TO_NEXT or PlaybackState.ACTION_STOP)
            .setState(if (t.playing) PlaybackState.STATE_PLAYING else PlaybackState.STATE_PAUSED,
                t.position, if (t.playing) 1f else 0f).build())
        val note = Notification.Builder(this, "music").setSmallIcon(android.R.drawable.ic_media_play)
            .setContentTitle(t.name).setContentText(t.artist).setOnlyAlertOnce(true)
            .setStyle(Notification.MediaStyle().setMediaSession(session.sessionToken).setShowActionsInCompactView(0,1,2))
        Bridge.cover?.let { note.setLargeIcon(it) }
        packageManager.getLaunchIntentForPackage(packageName)?.let {
            note.setContentIntent(PendingIntent.getActivity(this, 0, it, PendingIntent.FLAG_IMMUTABLE))
        }
        fun action(name:String, icon:Int) {
            note.addAction(icon, name, PendingIntent.getService(this, 0,
                Intent(this, MusicService::class.java).setAction(name), PendingIntent.FLAG_IMMUTABLE))
        }
        action("prev", android.R.drawable.ic_media_previous)
        action("toggle", if(t.playing) android.R.drawable.ic_media_pause else android.R.drawable.ic_media_play)
        action("next", android.R.drawable.ic_media_next)
        startForeground(71, note.build())
        if (!t.playing) {
            stopForeground(STOP_FOREGROUND_DETACH)
            if (!resume) releaseFocus()
            if (t.name.isEmpty()) stopSelf()
        } else if (!focused) {
            focused = audio.requestAudioFocus(focus) == AudioManager.AUDIOFOCUS_REQUEST_GRANTED
            if (!focused) Bridge.send("pause", 0)
        }
    }
    override fun onDestroy() {
        Bridge.service = null
        releaseFocus()
        unregisterReceiver(noisy)
        session.release()
        getSystemService(NotificationManager::class.java).cancel(71)
        super.onDestroy()
    }
}

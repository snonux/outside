package org.buetow.outside.platform

import android.Manifest
import android.app.Activity
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.location.Location
import android.location.LocationListener
import android.location.LocationManager
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import io.flutter.embedding.engine.plugins.FlutterPlugin
import io.flutter.embedding.engine.plugins.activity.ActivityAware
import io.flutter.embedding.engine.plugins.activity.ActivityPluginBinding
import io.flutter.plugin.common.MethodCall
import io.flutter.plugin.common.MethodChannel
import io.flutter.plugin.common.PluginRegistry

/**
 * What the app needs of Android itself; the methods are described in
 * lib/outside_platform.dart. The background job uses it without an
 * activity: only the two methods that ask for a permission need one.
 *
 * The location is the platform's own LocationManager: no Play services,
 * and so it works on a phone without them.
 */
class OutsidePlatformPlugin : FlutterPlugin, ActivityAware, MethodChannel.MethodCallHandler,
    PluginRegistry.RequestPermissionsResultListener {
    private var channel: MethodChannel? = null
    private lateinit var context: Context
    private var activity: ActivityPluginBinding? = null
    /** What goes on when the person has answered, by request code. */
    private val waiting = mutableMapOf<Int, (Boolean) -> Unit>()

    override fun onAttachedToEngine(binding: FlutterPlugin.FlutterPluginBinding) {
        context = binding.applicationContext
        channel = MethodChannel(binding.binaryMessenger, "org.buetow.outside/platform").also { it.setMethodCallHandler(this) }
    }

    override fun onDetachedFromEngine(binding: FlutterPlugin.FlutterPluginBinding) {
        channel?.setMethodCallHandler(null)
        channel = null
    }

    override fun onAttachedToActivity(binding: ActivityPluginBinding) {
        activity = binding.also { it.addRequestPermissionsResultListener(this) }
    }

    override fun onDetachedFromActivity() {
        activity?.removeRequestPermissionsResultListener(this)
        activity = null
        // Nobody will answer any more: go on without the permission.
        waiting.values.toList().also { waiting.clear() }.forEach { it(false) }
    }

    override fun onReattachedToActivityForConfigChanges(binding: ActivityPluginBinding) = onAttachedToActivity(binding)
    override fun onDetachedFromActivityForConfigChanges() = onDetachedFromActivity()

    override fun onMethodCall(call: MethodCall, result: MethodChannel.Result) {
        try {
            when (call.method) {
                "locate" -> ask(Manifest.permission.ACCESS_COARSE_LOCATION, LOCATE) { allowed ->
                    if (allowed) locate { result.success(it?.let { l -> listOf(l.latitude, l.longitude) }) } else result.success(null)
                }
                "askToNotify" ->
                    if (Build.VERSION.SDK_INT < 33) result.success(mayNotify())
                    else ask(Manifest.permission.POST_NOTIFICATIONS, NOTIFY) { result.success(mayNotify()) }
                "mayNotify" -> result.success(mayNotify())
                "notify" -> {
                    notify(call.argument<String>("tag") ?: "", call.argument<String>("title") ?: "", call.argument<String>("text") ?: "")
                    result.success(null)
                }
                "updateWidget" -> {
                    @Suppress("UNCHECKED_CAST")
                    OutsideWidget.update(context, call.arguments as Map<String, Any?>)
                    result.success(null)
                }
                "hasWidget" -> result.success(OutsideWidget.exists(context))
                else -> result.notImplemented()
            }
        } catch (e: Exception) {
            result.error("platform", e.message, null)
        }
    }

    private fun has(permission: String) =
        context.checkPermission(permission, android.os.Process.myPid(), android.os.Process.myUid()) == PackageManager.PERMISSION_GRANTED

    private fun ask(permission: String, code: Int, then: (Boolean) -> Unit) {
        val front: Activity? = activity?.activity
        when {
            has(permission) -> then(true)
            front == null || Build.VERSION.SDK_INT < 23 || waiting.containsKey(code) -> then(false)
            else -> {
                waiting[code] = then
                front.requestPermissions(arrayOf(permission), code)
            }
        }
    }

    override fun onRequestPermissionsResult(code: Int, permissions: Array<out String>, results: IntArray): Boolean {
        val then = waiting.remove(code) ?: return false
        then(results.firstOrNull() == PackageManager.PERMISSION_GRANTED)
        return true
    }

    /**
     * A recent position when there is one, otherwise the first a
     * provider gives. The network and "fused" providers are asked before
     * the satellites, which need an open sky and minutes.
     */
    @Suppress("MissingPermission", "DEPRECATION")
    private fun locate(done: (Location?) -> Unit) {
        val manager = context.getSystemService(Context.LOCATION_SERVICE) as LocationManager
        val providers = manager.getProviders(true).filter { it != LocationManager.PASSIVE_PROVIDER && (Build.VERSION.SDK_INT >= 31 || it != LocationManager.GPS_PROVIDER || has(Manifest.permission.ACCESS_FINE_LOCATION)) }
        val last = manager.getProviders(true).mapNotNull { runCatching { manager.getLastKnownLocation(it) }.getOrNull() }.maxByOrNull { it.time }
        if (last != null && System.currentTimeMillis() - last.time < RECENT) return done(last)
        if (providers.isEmpty()) return done(last)
        val handler = Handler(Looper.getMainLooper())
        var open = true
        lateinit var listener: LocationListener
        fun finish(at: Location?) {
            if (!open) return
            open = false
            handler.removeCallbacksAndMessages(null)
            manager.removeUpdates(listener)
            done(at)
        }
        listener = object : LocationListener {
            override fun onLocationChanged(at: Location) = finish(at)
            // Called on Android before 11, where they have no body.
            @Deprecated("Deprecated in Java")
            override fun onStatusChanged(provider: String?, status: Int, extras: Bundle?) {}
            override fun onProviderEnabled(provider: String) {}
            override fun onProviderDisabled(provider: String) {}
        }
        handler.postDelayed({ finish(last) }, PATIENCE)
        providers.forEach { runCatching { manager.requestLocationUpdates(it, 0L, 0f, listener, Looper.getMainLooper()) } }
    }

    private val notes: NotificationManager
        get() = context.getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager

    private fun mayNotify(): Boolean = Build.VERSION.SDK_INT < 24 || notes.areNotificationsEnabled()

    @Suppress("DEPRECATION")
    private fun notify(tag: String, title: String, text: String) {
        val builder = if (Build.VERSION.SDK_INT >= 26) {
            notes.createNotificationChannel(NotificationChannel(NEWS, "Weather and air", NotificationManager.IMPORTANCE_DEFAULT))
            Notification.Builder(context, NEWS)
        } else {
            Notification.Builder(context)
        }
        builder.setSmallIcon(R.drawable.ic_stat_outside).setContentTitle(title).setContentText(text)
            .setStyle(Notification.BigTextStyle().bigText(text)).setAutoCancel(true)
        context.packageManager.getLaunchIntentForPackage(context.packageName)?.let {
            it.flags = Intent.FLAG_ACTIVITY_NEW_TASK
            builder.setContentIntent(PendingIntent.getActivity(context, 0, it, PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE))
        }
        notes.notify(tag, 1, builder.build())
    }

    private companion object {
        const val LOCATE = 4101
        const val NOTIFY = 4102
        const val NEWS = "news"
        const val RECENT = 30 * 60 * 1000L
        const val PATIENCE = 20_000L
    }
}

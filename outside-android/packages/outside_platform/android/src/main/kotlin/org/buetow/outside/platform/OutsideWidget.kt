package org.buetow.outside.platform

import android.app.PendingIntent
import android.appwidget.AppWidgetManager
import android.appwidget.AppWidgetProvider
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.widget.RemoteViews
import org.json.JSONObject

/**
 * The home screen widget: the first place in three lines. It draws what
 * the app has handed it last, with the time that is from; it asks for
 * nothing itself, so it can be old but never empty for no reason.
 */
class OutsideWidget : AppWidgetProvider() {
    override fun onUpdate(context: Context, manager: AppWidgetManager, ids: IntArray) {
        ids.forEach { manager.updateAppWidget(it, views(context)) }
    }

    companion object {
        private const val STORE = "outside_widget"
        private const val KEY = "data"

        /** Keeps the data, for the redraw after a restart, and draws. */
        fun update(context: Context, data: Map<String, Any?>) {
            context.getSharedPreferences(STORE, Context.MODE_PRIVATE).edit().putString(KEY, JSONObject(data).toString()).apply()
            val manager = AppWidgetManager.getInstance(context) ?: return
            manager.updateAppWidget(ComponentName(context, OutsideWidget::class.java), views(context, JSONObject(data)))
        }

        fun exists(context: Context): Boolean {
            val manager = AppWidgetManager.getInstance(context) ?: return false
            return manager.getAppWidgetIds(ComponentName(context, OutsideWidget::class.java)).isNotEmpty()
        }

        private fun stored(context: Context): JSONObject? =
            context.getSharedPreferences(STORE, Context.MODE_PRIVATE).getString(KEY, null)?.let { runCatching { JSONObject(it) }.getOrNull() }

        private fun views(context: Context, data: JSONObject? = stored(context)): RemoteViews {
            val views = RemoteViews(context.packageName, R.layout.outside_widget)
            context.packageManager.getLaunchIntentForPackage(context.packageName)?.let {
                it.flags = Intent.FLAG_ACTIVITY_NEW_TASK
                val flags = PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
                views.setOnClickPendingIntent(R.id.widget_root, PendingIntent.getActivity(context, 0, it, flags))
            }
            if (data == null) return views
            views.setInt(R.id.widget_ground, "setColorFilter", data.optInt("ground", -1))
            val text = data.optInt("text", -0x1000000)
            val muted = data.optInt("muted", -0x777778)
            fun line(id: Int, key: String, color: Int) {
                views.setTextViewText(id, data.optString(key))
                views.setTextColor(id, color)
            }
            line(R.id.widget_temp, "temp", text)
            line(R.id.widget_title, "title", text)
            line(R.id.widget_line, "line", text)
            line(R.id.widget_air, "air", data.optInt("airColor", muted))
            line(R.id.widget_age, "age", muted)
            return views
        }
    }
}

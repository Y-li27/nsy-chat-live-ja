package local.replive.replay;

import android.app.Activity;
import android.app.AlertDialog;
import android.app.DatePickerDialog;
import android.content.DialogInterface;
import java.time.LocalDate;
import java.time.ZoneId;

final class ReplayDatePicker {
    private ReplayDatePicker() { }
    static void chooseRoom(Activity activity, ReplayData data, ReplayState state, Runnable changed) {
        java.util.List<ReplayData.Room> rooms = new java.util.ArrayList<>();
        for(ReplayData.Room room:data.rooms()) if(room.sourceStart!=null) rooms.add(room);
        if(rooms.isEmpty()) { failure(activity);return; }
        String[] names = new String[rooms.size()];for(int n=0;n<names.length;n++) names[n]=rooms.get(n).name;
        new AlertDialog.Builder(activity).setTitle("部屋を選ぶ").setItems(names,(dialog,which) -> show(activity,data,state,rooms.get(which).id,changed)).setNegativeButton("キャンセル",null).show();
    }
    static void show(Activity activity, ReplayData data, ReplayState root, String roomId, Runnable changed) {
        try {
            ReplayData.Room room = data.room(roomId); ReplayState state = root.forRoom(data,roomId);
            LocalDate first = ReplayDates.original(room.sourceStart, 0, room.duration);
            LocalDate last = first.plusDays(room.duration - 1);
            LocalDate current = first.plusDays(state.frame(room.duration).day);
            DatePickerDialog dialog = new DatePickerDialog(activity, (view, year, month, day) ->
                    seek(activity, data, state, room, LocalDate.of(year, month + 1, day), changed), current.getYear(), current.getMonthValue() - 1, current.getDayOfMonth());
            dialog.setTitle("指定した日付まで進める");
            dialog.getDatePicker().setMinDate(pickerMillis(first));
            dialog.getDatePicker().setMaxDate(pickerMillis(last));
            dialog.setButton(DialogInterface.BUTTON_POSITIVE, "移動", dialog);
            dialog.setButton(DialogInterface.BUTTON_NEUTRAL, "最後の日まで", (which, button) -> seek(activity, data, state, room, last, changed));
            dialog.show();
        } catch (RuntimeException error) { failure(activity); }
    }
    static long pickerMillis(LocalDate date) { return date.atStartOfDay(ZoneId.systemDefault()).toInstant().toEpochMilli(); }
    private static void seek(Activity activity, ReplayData data, ReplayState state, ReplayData.Room room, LocalDate selected, Runnable changed) {
        try { state.seek(data, ReplayDates.day(room.sourceStart, selected, room.duration)); ReplayAlarm.reschedule(activity); changed.run(); }
        catch (RuntimeException error) { failure(activity); }
    }
    private static void failure(Activity activity) {
        if (!activity.isFinishing()) new AlertDialog.Builder(activity).setTitle("日付へ移動できません").setMessage("元の日付範囲が使えません。データフォルダを読み直してください。")
                .setPositiveButton("OK", null).show();
    }
}

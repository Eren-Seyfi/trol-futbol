package oyun;

import android.app.Activity;
import android.os.Build;
import android.os.Bundle;
import android.util.Log;
import android.view.KeyEvent;
import android.view.View;
import android.view.WindowManager;
import android.window.OnBackInvokedDispatcher;

import java.net.InetAddress;
import java.net.NetworkInterface;
import java.net.SocketException;
import java.util.Collections;
import java.util.StringJoiner;

import oyun.mobile.EbitenView;
import oyun.mobile.Mobile;

/** Oyunu tam ekran açar; oyunun kendisi Go kütüphanesindedir. */
public class MainActivity extends Activity {
    private EbitenView game;

    @Override
    protected void onCreate(Bundle state) {
        super.onCreate(state);
        go.Seq.setContext(getApplicationContext()); // ses için gerekir
        Mobile.setDir(getFilesDir().getPath()); // ayarlar buraya kaydedilir
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        game = new EbitenView(this) {
            @Override
            protected void onErrorOnGameUpdate(Exception e) { // menüden çıkış da buraya düşer
                Log.e("Futbol", "oyun kapandı", e);
                finishAndRemoveTask();
                System.exit(0); // Ebitengine aynı süreçte ikinci kez başlayamaz
            }
        };
        setContentView(game);
        // Geri hareketi maçı bitirmesin: oyun onu Esc gibi işler.
        if (Build.VERSION.SDK_INT >= 33) {
            getOnBackInvokedDispatcher().registerOnBackInvokedCallback(
                    OnBackInvokedDispatcher.PRIORITY_DEFAULT, Mobile::back);
        }
    }

    @Override
    public boolean dispatchKeyEvent(KeyEvent event) { // Android 12 ve öncesinin geri tuşu
        if (event.getKeyCode() == KeyEvent.KEYCODE_BACK) {
            if (event.getAction() == KeyEvent.ACTION_UP) {
                Mobile.back();
            }
            return true;
        }
        return super.dispatchKeyEvent(event);
    }

    @Override
    public void onWindowFocusChanged(boolean focused) {
        super.onWindowFocusChanged(focused);
        if (focused) {
            Mobile.setAddrs(addresses()); // bu arada Wi-Fi değişmiş olabilir
            // Sistem çubuklarını gizle.
            getWindow().getDecorView().setSystemUiVisibility(
                    View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY
                    | View.SYSTEM_UI_FLAG_FULLSCREEN
                    | View.SYSTEM_UI_FLAG_HIDE_NAVIGATION
                    | View.SYSTEM_UI_FLAG_LAYOUT_STABLE
                    | View.SYSTEM_UI_FLAG_LAYOUT_FULLSCREEN
                    | View.SYSTEM_UI_FLAG_LAYOUT_HIDE_NAVIGATION);
        }
    }

    /** Telefonun ağ adresleri. Go bunları Android 11'den beri kendisi okuyamaz. */
    private static String addresses() {
        StringJoiner list = new StringJoiner(",");
        try {
            for (NetworkInterface card : Collections.list(NetworkInterface.getNetworkInterfaces())) {
                for (InetAddress address : Collections.list(card.getInetAddresses())) {
                    list.add(address.getHostAddress());
                }
            }
        } catch (SocketException | NullPointerException e) { // hiç ağ yoksa null döner
            Log.w("Futbol", "ağ adresleri okunamadı", e);
        }
        return list.toString();
    }

    @Override
    protected void onPause() {
        super.onPause();
        Mobile.suspend();
        game.suspendGame();
    }

    @Override
    protected void onResume() {
        super.onResume();
        game.resumeGame();
    }
}

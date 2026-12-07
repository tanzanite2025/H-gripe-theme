package gripe.learn.admin;

import android.net.Uri;

import com.google.androidbrowserhelper.trusted.LauncherActivity;

public final class LearnGripeAdminWebsiteLauncherActivity extends LauncherActivity {
    @Override
    protected Uri getLaunchingUrl() {
        return Uri.parse(getString(R.string.learn_gripe_admin_website_url));
    }
}

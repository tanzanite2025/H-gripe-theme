/** Keep the header usable before its component and global styles arrive. */
export const storefrontHeaderCriticalLayoutStyles = `
:where(.site-header-root){position:fixed;inset:0 0 auto;z-index:900;width:100%;color:var(--tz-text-primary,#14202b);font-family:inherit}
:where(.site-header-root,.site-header-root *){box-sizing:border-box}
:where(.site-header-surface){width:100%;padding:0;background:var(--tz-input-surface,#f1f5f9)}
:where(.site-header-mainbar){display:grid;grid-template-columns:minmax(0,clamp(10rem,14vw,17.5rem)) minmax(0,1fr) minmax(0,clamp(10rem,14vw,17.5rem));align-items:center;gap:clamp(.5rem,1vw,1rem);height:var(--tz-site-header-desktop-mainbar-height,64px);min-height:var(--tz-site-header-desktop-mainbar-height,64px);padding:0 2rem;border-bottom:1px solid rgba(20,32,43,.12)}
:where(.site-header-mainbar>div:first-child){display:flex;align-items:center;min-width:0}
:where(.site-header-brand){display:inline-flex;align-items:center;min-width:0;max-width:100%;text-decoration:none;background:transparent}
:where(.site-header-brand--desktop){width:17.5rem;height:3.4rem}
:where(.site-header-brand__image){display:block;width:100%;height:100%;max-width:100%;max-height:100%;object-fit:contain;object-position:left center;background:transparent}
:where([data-header-mega-nav]){display:flex;align-items:center;justify-content:center;gap:clamp(.25rem,.9vw,1.25rem);min-width:0}
:where([data-header-mega-nav]>.hidden){display:none}
:where(.site-header-menu-laser){display:inline-flex;align-items:center;justify-content:center;gap:.375rem;min-width:0;padding:.5rem clamp(.5rem,.6vw,.75rem) .75rem;border:0;background:transparent;color:inherit;font:inherit;font-size:clamp(.875rem,1.15vw,1.125rem);font-weight:800;line-height:1;cursor:pointer}
:where(.site-header-menu-laser__text){min-width:0;overflow:hidden;text-overflow:ellipsis;text-transform:uppercase;white-space:nowrap}
:where(.site-header-menu-laser__icon){width:.875rem;height:.875rem;flex-shrink:0}
:where(.site-header-actions){--site-header-action-width:4.5rem;--site-header-action-height:2.25rem;--site-header-action-icon-size:1.375rem;display:flex;align-items:center;justify-content:flex-end;gap:.38rem;min-width:0}
:where(.site-header-action-cell){position:relative;display:inline-flex;align-items:center;justify-content:center;flex:0 0 var(--site-header-action-width,4.5rem);width:var(--site-header-action-width,4.5rem);height:var(--site-header-action-height,2.25rem);min-width:0}
:where(.site-header-action-button){display:inline-flex;align-items:center;justify-content:center;gap:.34rem;width:100%;height:100%;padding:0 .5rem;border:0;border-radius:9999px;background:transparent;color:inherit;font:inherit;line-height:1;cursor:pointer}
:where(.site-header-search-trigger__icon,.site-header-language-trigger svg,.site-header-language-trigger img){display:block;width:var(--site-header-action-icon-size,1.375rem);height:var(--site-header-action-icon-size,1.375rem);flex-shrink:0}
:where(.site-header-language-trigger>span:first-child){display:inline-flex;align-items:center;justify-content:center;flex-shrink:0}
:where(.site-header-search-hint){display:none}
:where(.site-header-breadcrumb-row){display:flex;align-items:center;width:100%;height:var(--tz-site-header-desktop-breadcrumb-height,31px);min-width:0;background:var(--tz-input-surface,#f1f5f9)}
:where(.site-header-breadcrumb-list){display:flex;align-items:center;gap:.375rem;width:100%;min-width:0;margin:0;padding:0 2rem;list-style:none;font-size:.875rem;line-height:1.25}
:where(.site-header-breadcrumb-item,.breadcrumb-subnav-trigger){display:inline-flex;align-items:center;gap:.25rem;min-width:0}
:where(.site-header-breadcrumb-item svg){width:1rem;height:1rem;flex-shrink:0}
:where(.breadcrumb-subnav-trigger){padding:.25rem;border:0;background:transparent;color:inherit;font:inherit;cursor:pointer}
:where(.site-header-layout-spacer){width:100%;height:var(--tz-site-header-spacer-height,95px);flex:0 0 auto;pointer-events:none}
:where(.site-header-mobile-surface){width:100%;height:var(--tz-site-header-mobile-topbar-height,54px);margin:0;padding:0;background:var(--tz-surface-subtle,#f1f5f9)}
:where(.site-header-mobile-topbar){--site-header-action-height:2.75rem;--site-header-action-icon-size:1.5rem;display:grid;grid-template-columns:repeat(3,minmax(0,1fr));align-items:center;width:100%;height:var(--tz-site-header-mobile-topbar-height,54px);padding:0}
:where(.site-header-mobile-account-slot,.site-header-mobile-brand-slot){display:flex;align-items:center;min-width:0}
:where(.site-header-mobile-brand-slot,.site-header-brand--mobile){justify-content:center}
:where(.site-header-brand--mobile){width:100%;height:48px}
:where(.site-header-brand--mobile .site-header-brand__image){width:48px;height:48px;max-width:48px;max-height:48px;object-position:center}
:where(.site-header-mobile-account-trigger,.site-header-mobile-tools-trigger,.site-header-mobile-guides-trigger){display:inline-flex;align-items:center;justify-content:center;width:2.75rem;height:2.75rem;padding:0;border:0;background:transparent;color:inherit;cursor:pointer}
:where(.site-header-mobile-account-trigger svg,.site-header-mobile-tools-trigger svg,.site-header-mobile-guides-trigger svg){width:1.5rem;height:1.5rem}
:where(.site-header-actions--mobile){--site-header-action-height:2.75rem;--site-header-action-icon-size:1.5rem;gap:clamp(.75rem,4vw,1rem);width:100%;padding-inline-end:max(.25rem,env(safe-area-inset-right))}
:where(.site-header-actions--mobile .site-header-action-cell){flex-basis:2.75rem;width:2.75rem}
:where(.site-header-mobile-nav-row){width:100%;height:var(--tz-site-header-mobile-nav-height,44px);margin:0;padding:0;background:var(--tz-mobile-bottom-chrome-surface,#f1f5f9)}
:where(.site-header-mobile-nav){display:grid;grid-template-columns:auto minmax(0,1fr) auto;align-items:center;gap:.5rem;width:100%;height:100%;padding:0 .65rem}
:where(.site-header-mobile-nav__arrow){display:inline-flex;align-items:center;justify-content:center;width:2.125rem;height:2.125rem;min-height:2.125rem;flex:0 0 2.125rem;border-radius:9999px}
:where(html[dir=rtl] .site-header-mobile-nav__arrow svg){transform:scaleX(-1)}
:where(.site-header-mobile-nav__scroll){display:flex;align-items:center;height:100%;min-width:0;overflow-x:auto;overflow-y:hidden}
:where(.site-header-mobile-nav__list){display:flex;align-items:center;gap:.5rem;width:max-content;min-width:100%;flex:0 0 auto}
:where(.site-header-mobile-nav__button){display:inline-flex;align-items:center;justify-content:center;gap:.4rem;flex:none;inline-size:max-content;min-inline-size:6.25rem;min-height:2rem;padding:.4rem .8rem;border-radius:9999px;font:inherit;font-size:.875rem;font-weight:650;line-height:1.25;white-space:nowrap}
:where(.site-header-mobile-nav__button svg){width:.875rem;height:.875rem;flex-shrink:0}
:where(.site-header-mobile-account-trigger__icon){width:1.5rem;height:1.5rem;flex:0 0 1.5rem}
:where(.site-header-language-label--mobile){display:none}
:where(.header-mega){position:absolute;top:calc(100% - 1px);left:50%;z-index:116;width:100vw;transform:translateX(-50%);color:var(--tz-text-primary,#14202b)}
:where(.header-mega,.header-mega *){box-sizing:border-box}
:where(.header-mega__shell){position:relative;z-index:1;max-height:calc(100vh - var(--site-header-overlay-offset,95px) - 18px);border:1px solid #059669;background:var(--tz-card-surface,#fff)}
:where(.header-mega__mobile-header){display:none}
:where(.header-mega__content){max-height:calc(100vh - var(--site-header-overlay-offset,95px) - 74px);overflow:auto;padding:18px clamp(16px,3.4vw,48px) 54px}
:where(.header-mega__below-panel-backdrop){position:absolute;top:100%;right:0;left:0;height:100vh;background:rgba(15,23,42,.18)}
:where(.header-mega__collapse){position:absolute;bottom:10px;right:50%;transform:translateX(50%);display:grid;place-items:center;width:34px;height:34px;border:1px solid #059669;border-radius:50%;background:#fff;cursor:pointer}
:where(.header-mega__grid,.header-mega__products-grid){display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:16px}
:where(.header-mega-card__main,.header-mega-card__child){display:flex;align-items:center;gap:12px;padding:12px;color:inherit;text-decoration:none}
:where(.header-mega-card__body,.header-mega-card__children){display:grid;gap:8px}
:where(.header-mega-card__icon){flex:0 0 24px}
:where(.header-mega svg){width:20px;height:20px}
:where(.header-mega-card__title){font-weight:700}
:where(.header-mega-card__glow){display:none}
:where(.header-mega__shop-loading){grid-column:1/-1;display:grid;gap:12px;min-height:120px;align-content:center;justify-items:start}
.site-header-root .site-header-surface{padding:0}
.site-header-root .site-header-mobile-surface{margin:0;padding:0}
.site-header-root .site-header-mobile-nav-row{margin:0;padding:0}
@media(max-width:1279px){
:where(.header-mega){position:fixed;inset:calc(var(--site-header-overlay-offset,var(--tz-site-header-mobile-stack-height,130px)) - 1px) 2px auto;z-index:10010;width:auto;transform:none}
:where(.header-mega__shell){border-radius:14px}
:where(.header-mega__grid,.header-mega__products-grid){grid-template-columns:minmax(0,1fr)}
:where(.site-header-mainbar){grid-template-columns:minmax(0,1fr) minmax(0,1fr);grid-template-rows:var(--tz-site-header-mobile-topbar-height,54px) var(--tz-site-header-mobile-nav-height,44px);height:calc(var(--tz-site-header-mobile-topbar-height,54px) + var(--tz-site-header-mobile-nav-height,44px));gap:0;padding:0 .75rem}
:where(.site-header-mainbar>[data-header-mega-nav]){grid-column:1/-1;grid-row:2;justify-content:space-around;gap:0}
:where(.site-header-mainbar>.site-header-actions){grid-column:2;grid-row:1}
:where(.site-header-brand--desktop){width:min(100%,10.5rem);height:48px}
:where(.site-header-menu-laser){padding:.5rem .125rem;font-size:clamp(.625rem,2vw,.875rem)}
:where(.site-header-breadcrumb-row){height:var(--tz-site-header-mobile-breadcrumb-height,32px)}
:where(.site-header-breadcrumb-list){padding:0 .75rem}
:where(.site-header-layout-spacer){height:var(--tz-site-header-spacer-height,130px)}
}
@media(max-width:767px){
:where(.header-mega){inset:0;display:grid;align-items:center;padding:calc(env(safe-area-inset-top,0px) + 2px) calc(env(safe-area-inset-right,0px) + 2px) calc(env(safe-area-inset-bottom,0px) + 2px) calc(env(safe-area-inset-left,0px) + 2px)}
:where(.header-mega__below-panel-backdrop){inset:0;height:auto}
:where(.header-mega__shell){display:flex;flex-direction:column;height:var(--tz-mobile-dialog-max-height,100%);max-height:none;border-radius:.75rem;border-color:var(--tz-border-subtle,#cbd5e1)}
:where(.header-mega__mobile-header){display:flex;flex-shrink:0;align-items:center;justify-content:space-between;gap:.75rem;padding:.75rem 1rem;border-bottom:1px solid var(--tz-border-subtle,#cbd5e1)}
:where(.header-mega__content){flex:1 1 auto;min-height:0;max-height:none;padding:10px}
:where(.header-mega__collapse){display:none}
}
`

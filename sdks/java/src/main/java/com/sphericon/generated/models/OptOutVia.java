package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * How a person stopped on a Channel (ADR 0077, ADR 0213): a STOP keyword or `/stop` (keyword), a message&apos;s unsubscribe button (button) or link, on email the page that link leads to (link), a mailbox provider&apos;s one-click request on an email&apos;s `List-Unsubscribe` link (one_click), a blocked bot (block), a send the provider refused because the person had stopped at the provider (refused_send), an opt-out recorded by hand in the app or by an Agent connection, which reached the Workspace by another route (manual), one recorded through the external API by an API token (api), the one opt-out the customer&apos;s server lifts (ADR 0270), one brought by an import from another platform (imported), one carried from the Contact&apos;s previous email or phone when it changed (address_change), or one a Rule&apos;s Action or an Automation&apos;s Step recorded (action, ADR 0277)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum OptOutVia implements ValuedEnum {
    Keyword("keyword"),
    Button("button"),
    Block("block"),
    Link("link"),
    One_click("one_click"),
    Refused_send("refused_send"),
    Manual("manual"),
    Api("api"),
    Imported("imported"),
    Address_change("address_change"),
    Action("action");
    public final String value;
    OptOutVia(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static OptOutVia forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "keyword": return Keyword;
            case "button": return Button;
            case "block": return Block;
            case "link": return Link;
            case "one_click": return One_click;
            case "refused_send": return Refused_send;
            case "manual": return Manual;
            case "api": return Api;
            case "imported": return Imported;
            case "address_change": return Address_change;
            case "action": return Action;
            default: return null;
        }
    }
}

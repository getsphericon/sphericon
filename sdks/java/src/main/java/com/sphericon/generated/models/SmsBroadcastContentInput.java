package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * SMS&apos;s content of a Broadcast (ADR 0078), the same Message content as an SMS step. On create anomitted field takes its default (an empty text, link tracking on); on update an omitted fieldkeeps its value.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SmsBroadcastContentInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SmsBroadcastContentInput} and sets the default values.
     */
    public SmsBroadcastContentInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SmsBroadcastContentInput}
     */
    @jakarta.annotation.Nonnull
    public static SmsBroadcastContentInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SmsBroadcastContentInput();
    }
    /**
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * Gets the channel property value. The Channel the content is for: the Broadcast&apos;s own, which an update cannot change
     * @return a {@link SmsBroadcastContentInputChannel}
     */
    @jakarta.annotation.Nullable
    public SmsBroadcastContentInputChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(SmsBroadcastContentInputChannel::forValue)); });
        deserializerMap.put("linkTracking", (n) -> { this.setLinkTracking(n.getBooleanValue()); });
        deserializerMap.put("text", (n) -> { this.setText(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the linkTracking property value. Whether each http(s) link of the text goes out as a short tracked link on the Tracking domain, whose clicks record `message.clicked` (ADR 0083). On when omitted.
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getLinkTracking() {
        return this.backingStore.get("linkTracking");
    }
    /**
     * Gets the text property value. The text, plain, with Liquid merge tags; nothing is appended to it. Schedule refuses a blank one, and a save one over the part limit, its links counted as short links while `linkTracking` is on.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getText() {
        return this.backingStore.get("text");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeBooleanValue("linkTracking", this.getLinkTracking());
        writer.writeStringValue("text", this.getText());
    }
    /**
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
    /**
     * Sets the channel property value. The Channel the content is for: the Broadcast&apos;s own, which an update cannot change
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final SmsBroadcastContentInputChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the linkTracking property value. Whether each http(s) link of the text goes out as a short tracked link on the Tracking domain, whose clicks record `message.clicked` (ADR 0083). On when omitted.
     * @param value Value to set for the linkTracking property.
     */
    public void setLinkTracking(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("linkTracking", value);
    }
    /**
     * Sets the text property value. The text, plain, with Liquid merge tags; nothing is appended to it. Schedule refuses a blank one, and a save one over the part limit, its links counted as short links while `linkTracking` is on.
     * @param value Value to set for the text property.
     */
    public void setText(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("text", value);
    }
}

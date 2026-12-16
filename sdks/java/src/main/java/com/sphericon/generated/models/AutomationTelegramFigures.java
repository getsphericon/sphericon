package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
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
 * Telegram engagement for this Automation.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationTelegramFigures implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationTelegramFigures} and sets the default values.
     */
    public AutomationTelegramFigures() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationTelegramFigures}
     */
    @jakarta.annotation.Nonnull
    public static AutomationTelegramFigures createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AutomationTelegramFigures();
    }
    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return a {@link Map<String, Object>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, Object> getAdditionalData() {
        Map<String, Object> value = this.backingStore.get("additionalData");
        if(value == null) {
            value = new HashMap<>();
            this.setAdditionalData(value);
        }
        return value;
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
     * Gets the channel property value. The channel property
     * @return a {@link AutomationTelegramFiguresChannel}
     */
    @jakarta.annotation.Nullable
    public AutomationTelegramFiguresChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * Gets the clicks property value. Human click Events on this Channel, including repeated clicks.
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getClicks() {
        return this.backingStore.get("clicks");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(AutomationTelegramFiguresChannel::forValue)); });
        deserializerMap.put("clicks", (n) -> { this.setClicks(n.getIntegerValue()); });
        deserializerMap.put("unsubscribed", (n) -> { this.setUnsubscribed(n.getIntegerValue()); });
        return deserializerMap;
    }
    /**
     * Gets the unsubscribed property value. Outbound messages answered by an opt-out. The count survives a Contact&apos;s Erasure.
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getUnsubscribed() {
        return this.backingStore.get("unsubscribed");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeIntegerValue("clicks", this.getClicks());
        writer.writeIntegerValue("unsubscribed", this.getUnsubscribed());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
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
     * Sets the channel property value. The channel property
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final AutomationTelegramFiguresChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the clicks property value. Human click Events on this Channel, including repeated clicks.
     * @param value Value to set for the clicks property.
     */
    public void setClicks(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("clicks", value);
    }
    /**
     * Sets the unsubscribed property value. Outbound messages answered by an opt-out. The count survives a Contact&apos;s Erasure.
     * @param value Value to set for the unsubscribed property.
     */
    public void setUnsubscribed(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("unsubscribed", value);
    }
}

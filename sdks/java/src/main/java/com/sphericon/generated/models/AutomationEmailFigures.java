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
 * Email delivery and engagement for this Automation.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationEmailFigures implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationEmailFigures} and sets the default values.
     */
    public AutomationEmailFigures() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationEmailFigures}
     */
    @jakarta.annotation.Nonnull
    public static AutomationEmailFigures createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AutomationEmailFigures();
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
     * Gets the bounced property value. Outbound messages with a bounce stamp.
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getBounced() {
        return this.backingStore.get("bounced");
    }
    /**
     * Gets the captured property value. Outbound messages captured by a Test inbox.
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getCaptured() {
        return this.backingStore.get("captured");
    }
    /**
     * Gets the channel property value. The channel property
     * @return a {@link AutomationEmailFiguresChannel}
     */
    @jakarta.annotation.Nullable
    public AutomationEmailFiguresChannel getChannel() {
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
     * Gets the complained property value. Outbound messages with a complaint stamp.
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getComplained() {
        return this.backingStore.get("complained");
    }
    /**
     * Gets the delivered property value. Outbound messages with a provider delivery stamp, excluding Test inbox captures.
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getDelivered() {
        return this.backingStore.get("delivered");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(9);
        deserializerMap.put("bounced", (n) -> { this.setBounced(n.getIntegerValue()); });
        deserializerMap.put("captured", (n) -> { this.setCaptured(n.getIntegerValue()); });
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(AutomationEmailFiguresChannel::forValue)); });
        deserializerMap.put("clicks", (n) -> { this.setClicks(n.getIntegerValue()); });
        deserializerMap.put("complained", (n) -> { this.setComplained(n.getIntegerValue()); });
        deserializerMap.put("delivered", (n) -> { this.setDelivered(n.getIntegerValue()); });
        deserializerMap.put("machineOpens", (n) -> { this.setMachineOpens(n.getObjectValue(OpenCount::createFromDiscriminatorValue)); });
        deserializerMap.put("opens", (n) -> { this.setOpens(n.getObjectValue(OpenCount::createFromDiscriminatorValue)); });
        deserializerMap.put("unsubscribed", (n) -> { this.setUnsubscribed(n.getIntegerValue()); });
        return deserializerMap;
    }
    /**
     * Gets the machineOpens property value. Machine open Events, including repeats.
     * @return a {@link OpenCount}
     */
    @jakarta.annotation.Nullable
    public OpenCount getMachineOpens() {
        return this.backingStore.get("machineOpens");
    }
    /**
     * Gets the opens property value. Human open Events, including repeats.
     * @return a {@link OpenCount}
     */
    @jakarta.annotation.Nullable
    public OpenCount getOpens() {
        return this.backingStore.get("opens");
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
        writer.writeIntegerValue("bounced", this.getBounced());
        writer.writeIntegerValue("captured", this.getCaptured());
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeIntegerValue("clicks", this.getClicks());
        writer.writeIntegerValue("complained", this.getComplained());
        writer.writeIntegerValue("delivered", this.getDelivered());
        writer.writeObjectValue("machineOpens", this.getMachineOpens());
        writer.writeObjectValue("opens", this.getOpens());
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
     * Sets the bounced property value. Outbound messages with a bounce stamp.
     * @param value Value to set for the bounced property.
     */
    public void setBounced(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("bounced", value);
    }
    /**
     * Sets the captured property value. Outbound messages captured by a Test inbox.
     * @param value Value to set for the captured property.
     */
    public void setCaptured(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("captured", value);
    }
    /**
     * Sets the channel property value. The channel property
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final AutomationEmailFiguresChannel value) {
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
     * Sets the complained property value. Outbound messages with a complaint stamp.
     * @param value Value to set for the complained property.
     */
    public void setComplained(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("complained", value);
    }
    /**
     * Sets the delivered property value. Outbound messages with a provider delivery stamp, excluding Test inbox captures.
     * @param value Value to set for the delivered property.
     */
    public void setDelivered(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("delivered", value);
    }
    /**
     * Sets the machineOpens property value. Machine open Events, including repeats.
     * @param value Value to set for the machineOpens property.
     */
    public void setMachineOpens(@jakarta.annotation.Nullable final OpenCount value) {
        this.backingStore.set("machineOpens", value);
    }
    /**
     * Sets the opens property value. Human open Events, including repeats.
     * @param value Value to set for the opens property.
     */
    public void setOpens(@jakarta.annotation.Nullable final OpenCount value) {
        this.backingStore.set("opens", value);
    }
    /**
     * Sets the unsubscribed property value. Outbound messages answered by an opt-out. The count survives a Contact&apos;s Erasure.
     * @param value Value to set for the unsubscribed property.
     */
    public void setUnsubscribed(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("unsubscribed", value);
    }
}

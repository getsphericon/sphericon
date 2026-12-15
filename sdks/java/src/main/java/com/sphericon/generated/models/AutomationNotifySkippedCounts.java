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
 * How many times a Notify step was skipped, by reason
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationNotifySkippedCounts implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationNotifySkippedCounts} and sets the default values.
     */
    public AutomationNotifySkippedCounts() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationNotifySkippedCounts}
     */
    @jakarta.annotation.Nonnull
    public static AutomationNotifySkippedCounts createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AutomationNotifySkippedCounts();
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
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("noMembers", (n) -> { this.setNoMembers(n.getIntegerValue()); });
        deserializerMap.put("noSystemSender", (n) -> { this.setNoSystemSender(n.getIntegerValue()); });
        deserializerMap.put("notifyCap", (n) -> { this.setNotifyCap(n.getIntegerValue()); });
        deserializerMap.put("renderFailed", (n) -> { this.setRenderFailed(n.getIntegerValue()); });
        return deserializerMap;
    }
    /**
     * Gets the noMembers property value. Every Member the Step names had left the Workspace
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getNoMembers() {
        return this.backingStore.get("noMembers");
    }
    /**
     * Gets the noSystemSender property value. The Instance has no outbound mail, so no System sender
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getNoSystemSender() {
        return this.backingStore.get("noSystemSender");
    }
    /**
     * Gets the notifyCap property value. The Workspace&apos;s hourly cap of Notices was reached
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getNotifyCap() {
        return this.backingStore.get("notifyCap");
    }
    /**
     * Gets the renderFailed property value. The text could not be rendered with the Contact&apos;s data
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getRenderFailed() {
        return this.backingStore.get("renderFailed");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeIntegerValue("noMembers", this.getNoMembers());
        writer.writeIntegerValue("noSystemSender", this.getNoSystemSender());
        writer.writeIntegerValue("notifyCap", this.getNotifyCap());
        writer.writeIntegerValue("renderFailed", this.getRenderFailed());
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
     * Sets the noMembers property value. Every Member the Step names had left the Workspace
     * @param value Value to set for the noMembers property.
     */
    public void setNoMembers(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("noMembers", value);
    }
    /**
     * Sets the noSystemSender property value. The Instance has no outbound mail, so no System sender
     * @param value Value to set for the noSystemSender property.
     */
    public void setNoSystemSender(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("noSystemSender", value);
    }
    /**
     * Sets the notifyCap property value. The Workspace&apos;s hourly cap of Notices was reached
     * @param value Value to set for the notifyCap property.
     */
    public void setNotifyCap(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("notifyCap", value);
    }
    /**
     * Sets the renderFailed property value. The text could not be rendered with the Contact&apos;s data
     * @param value Value to set for the renderFailed property.
     */
    public void setRenderFailed(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("renderFailed", value);
    }
}

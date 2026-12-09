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
 * Result of a segment preview
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class PreviewSegmentResult implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link PreviewSegmentResult} and sets the default values.
     */
    public PreviewSegmentResult() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link PreviewSegmentResult}
     */
    @jakarta.annotation.Nonnull
    public static PreviewSegmentResult createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new PreviewSegmentResult();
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
     * Gets the count property value. Number of contacts matching the condition, before Suppression and Unsubscribe
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getCount() {
        return this.backingStore.get("count");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("count", (n) -> { this.setCount(n.getIntegerValue()); });
        deserializerMap.put("recipients", (n) -> { this.setRecipients(n.getIntegerValue()); });
        deserializerMap.put("unknownEngagement", (n) -> { this.setUnknownEngagement(n.getIntegerValue()); });
        return deserializerMap;
    }
    /**
     * Gets the recipients property value. Number of matching contacts a Broadcast on the asked Channel would take now: those with aDestination on it that is neither suppressed nor unsubscribed (on Telegram, an eligible Bindingon the routed Integration). The figure Schedule answers too. Absent unless a channel was given.
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getRecipients() {
        return this.backingStore.get("recipients");
    }
    /**
     * Gets the unknownEngagement property value. Number of contacts the condition leaves out because their engagement is unknown: it counts theiropens or clicks, and their Destination on that Channel is not tracked now (its Engagementtracking consent, else the Workspace&apos;s default). They match neither the test nor its negation.
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getUnknownEngagement() {
        return this.backingStore.get("unknownEngagement");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeIntegerValue("count", this.getCount());
        writer.writeIntegerValue("recipients", this.getRecipients());
        writer.writeIntegerValue("unknownEngagement", this.getUnknownEngagement());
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
     * Sets the count property value. Number of contacts matching the condition, before Suppression and Unsubscribe
     * @param value Value to set for the count property.
     */
    public void setCount(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("count", value);
    }
    /**
     * Sets the recipients property value. Number of matching contacts a Broadcast on the asked Channel would take now: those with aDestination on it that is neither suppressed nor unsubscribed (on Telegram, an eligible Bindingon the routed Integration). The figure Schedule answers too. Absent unless a channel was given.
     * @param value Value to set for the recipients property.
     */
    public void setRecipients(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("recipients", value);
    }
    /**
     * Sets the unknownEngagement property value. Number of contacts the condition leaves out because their engagement is unknown: it counts theiropens or clicks, and their Destination on that Channel is not tracked now (its Engagementtracking consent, else the Workspace&apos;s default). They match neither the test nor its negation.
     * @param value Value to set for the unknownEngagement property.
     */
    public void setUnknownEngagement(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("unknownEngagement", value);
    }
}

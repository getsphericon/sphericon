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
 * The messages a rate is counted over: the Broadcast and Automation messages with Engagement tracking
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AnalyticsClickCohort implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AnalyticsClickCohort} and sets the default values.
     */
    public AnalyticsClickCohort() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AnalyticsClickCohort}
     */
    @jakarta.annotation.Nonnull
    public static AnalyticsClickCohort createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AnalyticsClickCohort();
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
     * Gets the clicked property value. Tracked messages a person clicked, each once
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getClicked() {
        return this.backingStore.get("clicked");
    }
    /**
     * Gets the clickRate property value. Clicked  tracked (01)
     * @return a {@link Float}
     */
    @jakarta.annotation.Nullable
    public Float getClickRate() {
        return this.backingStore.get("clickRate");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("clicked", (n) -> { this.setClicked(n.getIntegerValue()); });
        deserializerMap.put("clickRate", (n) -> { this.setClickRate(n.getFloatValue()); });
        deserializerMap.put("tracked", (n) -> { this.setTracked(n.getIntegerValue()); });
        deserializerMap.put("untracked", (n) -> { this.setUntracked(n.getIntegerValue()); });
        return deserializerMap;
    }
    /**
     * Gets the tracked property value. Tracked messages: the denominator of the click rate and, on email, of the open rate
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getTracked() {
        return this.backingStore.get("tracked");
    }
    /**
     * Gets the untracked property value. Broadcast and Automation messages with no tracking, in no rate
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getUntracked() {
        return this.backingStore.get("untracked");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeIntegerValue("clicked", this.getClicked());
        writer.writeFloatValue("clickRate", this.getClickRate());
        writer.writeIntegerValue("tracked", this.getTracked());
        writer.writeIntegerValue("untracked", this.getUntracked());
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
     * Sets the clicked property value. Tracked messages a person clicked, each once
     * @param value Value to set for the clicked property.
     */
    public void setClicked(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("clicked", value);
    }
    /**
     * Sets the clickRate property value. Clicked  tracked (01)
     * @param value Value to set for the clickRate property.
     */
    public void setClickRate(@jakarta.annotation.Nullable final Float value) {
        this.backingStore.set("clickRate", value);
    }
    /**
     * Sets the tracked property value. Tracked messages: the denominator of the click rate and, on email, of the open rate
     * @param value Value to set for the tracked property.
     */
    public void setTracked(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("tracked", value);
    }
    /**
     * Sets the untracked property value. Broadcast and Automation messages with no tracking, in no rate
     * @param value Value to set for the untracked property.
     */
    public void setUntracked(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("untracked", value);
    }
}

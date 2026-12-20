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
 * One armed use of a segment (ADR 0316): the version it pinned stays its audience until the use is disarmed or adopts a newer one
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SegmentUse implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SegmentUse} and sets the default values.
     */
    public SegmentUse() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SegmentUse}
     */
    @jakarta.annotation.Nonnull
    public static SegmentUse createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SegmentUse();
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
     * Gets the channel property value. The channel of a broadcast; null for an automation and an on-site form
     * @return a {@link BroadcastChannel}
     */
    @jakarta.annotation.Nullable
    public BroadcastChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(BroadcastChannel::forValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(UsedByKind::forValue)); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        deserializerMap.put("segmentVersion", (n) -> { this.setSegmentVersion(n.getIntegerValue()); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. The id of the broadcast, automation or on-site form, by its kind
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the kind property value. What kind of use this is: a scheduled or sending `broadcast`, an active `automation` whose live version starts when a contact enters the segment, or a published `onsiteForm` whose audience is in or outside the segment. No other kind is a use
     * @return a {@link UsedByKind}
     */
    @jakarta.annotation.Nullable
    public UsedByKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the name property value. The name of the broadcast, automation or on-site form
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getName() {
        return this.backingStore.get("name");
    }
    /**
     * Gets the segmentVersion property value. The number of the segment version the use pinned
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getSegmentVersion() {
        return this.backingStore.get("segmentVersion");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeStringValue("id", this.getId());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeStringValue("name", this.getName());
        writer.writeIntegerValue("segmentVersion", this.getSegmentVersion());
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
     * Sets the channel property value. The channel of a broadcast; null for an automation and an on-site form
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final BroadcastChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the id property value. The id of the broadcast, automation or on-site form, by its kind
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the kind property value. What kind of use this is: a scheduled or sending `broadcast`, an active `automation` whose live version starts when a contact enters the segment, or a published `onsiteForm` whose audience is in or outside the segment. No other kind is a use
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final UsedByKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the name property value. The name of the broadcast, automation or on-site form
     * @param value Value to set for the name property.
     */
    public void setName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("name", value);
    }
    /**
     * Sets the segmentVersion property value. The number of the segment version the use pinned
     * @param value Value to set for the segmentVersion property.
     */
    public void setSegmentVersion(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("segmentVersion", value);
    }
}

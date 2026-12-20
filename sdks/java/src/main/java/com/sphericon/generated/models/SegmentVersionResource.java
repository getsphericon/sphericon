package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.time.OffsetDateTime;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * One state of a segment&apos;s condition (ADR 0316): immutable, numbered from 1 within the segment. Saving a changed condition makes the next one; a rename, an archive and a save that changes nothing make none.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SegmentVersionResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SegmentVersionResource} and sets the default values.
     */
    public SegmentVersionResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SegmentVersionResource}
     */
    @jakarta.annotation.Nonnull
    public static SegmentVersionResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SegmentVersionResource();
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
     * Gets the author property value. Who made the version; null for the first version of a segment that existed before versions were kept, and for a version a job made. Both its times are the version&apos;s `createdAt`
     * @return a {@link Author}
     */
    @jakarta.annotation.Nullable
    public Author getAuthor() {
        return this.backingStore.get("author");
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
     * Gets the condition property value. The condition of this state: the tree of tests
     * @return a {@link SegmentCondition}
     */
    @jakarta.annotation.Nullable
    public SegmentCondition getCondition() {
        return this.backingStore.get("condition");
    }
    /**
     * Gets the createdAt property value. When the version was made
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getCreatedAt() {
        return this.backingStore.get("createdAt");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("author", (n) -> { this.setAuthor(n.getObjectValue(Author::createFromDiscriminatorValue)); });
        deserializerMap.put("condition", (n) -> { this.setCondition(n.getObjectValue(SegmentCondition::createFromDiscriminatorValue)); });
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("number", (n) -> { this.setNumber(n.getIntegerValue()); });
        return deserializerMap;
    }
    /**
     * Gets the number property value. The version&apos;s number within its segment: 1 for the first state, then 2, 3
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getNumber() {
        return this.backingStore.get("number");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("author", this.getAuthor());
        writer.writeObjectValue("condition", this.getCondition());
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeIntegerValue("number", this.getNumber());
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
     * Sets the author property value. Who made the version; null for the first version of a segment that existed before versions were kept, and for a version a job made. Both its times are the version&apos;s `createdAt`
     * @param value Value to set for the author property.
     */
    public void setAuthor(@jakarta.annotation.Nullable final Author value) {
        this.backingStore.set("author", value);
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
     * Sets the condition property value. The condition of this state: the tree of tests
     * @param value Value to set for the condition property.
     */
    public void setCondition(@jakarta.annotation.Nullable final SegmentCondition value) {
        this.backingStore.set("condition", value);
    }
    /**
     * Sets the createdAt property value. When the version was made
     * @param value Value to set for the createdAt property.
     */
    public void setCreatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("createdAt", value);
    }
    /**
     * Sets the number property value. The version&apos;s number within its segment: 1 for the first state, then 2, 3
     * @param value Value to set for the number property.
     */
    public void setNumber(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("number", value);
    }
}

package com.sphericon.generated.models;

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
 * The moment form of a request&apos;s schedule, as an absolute instant
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class MomentScheduleInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link MomentScheduleInput} and sets the default values.
     */
    public MomentScheduleInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link MomentScheduleInput}
     */
    @jakarta.annotation.Nonnull
    public static MomentScheduleInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new MomentScheduleInput();
    }
    /**
     * Gets the at property value. The instant the broadcast should be sent at
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getAt() {
        return this.backingStore.get("at");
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(2);
        deserializerMap.put("at", (n) -> { this.setAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(MomentScheduleInputKind::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link MomentScheduleInputKind}
     */
    @jakarta.annotation.Nullable
    public MomentScheduleInputKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeOffsetDateTimeValue("at", this.getAt());
        writer.writeEnumValue("kind", this.getKind());
    }
    /**
     * Sets the at property value. The instant the broadcast should be sent at
     * @param value Value to set for the at property.
     */
    public void setAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("at", value);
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
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final MomentScheduleInputKind value) {
        this.backingStore.set("kind", value);
    }
}

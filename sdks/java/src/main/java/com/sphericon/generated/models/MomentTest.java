package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.time.LocalDate;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * A test of a moment: before or after a calendar day. The day begins and ends in the workspace&apos;stime zone, where a date without a time, or a date-time without a UTC offset, is read too; abirthday is a date, compared with the day as one. A missing value, or one that is neither a datenor a date-time, fails it.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class MomentTest implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link MomentTest} and sets the default values.
     */
    public MomentTest() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link MomentTest}
     */
    @jakarta.annotation.Nonnull
    public static MomentTest createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new MomentTest();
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
     * Gets the day property value. The calendar day compared with
     * @return a {@link LocalDate}
     */
    @jakarta.annotation.Nullable
    public LocalDate getDay() {
        return this.backingStore.get("day");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("day", (n) -> { this.setDay(n.getLocalDateValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(MomentTestKind::forValue)); });
        deserializerMap.put("operator", (n) -> { this.setOperator(n.getEnumValue(MomentOperator::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link MomentTestKind}
     */
    @jakarta.annotation.Nullable
    public MomentTestKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the operator property value. Which side of `day` the moment is on
     * @return a {@link MomentOperator}
     */
    @jakarta.annotation.Nullable
    public MomentOperator getOperator() {
        return this.backingStore.get("operator");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeLocalDateValue("day", this.getDay());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeEnumValue("operator", this.getOperator());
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
     * Sets the day property value. The calendar day compared with
     * @param value Value to set for the day property.
     */
    public void setDay(@jakarta.annotation.Nullable final LocalDate value) {
        this.backingStore.set("day", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final MomentTestKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the operator property value. Which side of `day` the moment is on
     * @param value Value to set for the operator property.
     */
    public void setOperator(@jakarta.annotation.Nullable final MomentOperator value) {
        this.backingStore.set("operator", value);
    }
}

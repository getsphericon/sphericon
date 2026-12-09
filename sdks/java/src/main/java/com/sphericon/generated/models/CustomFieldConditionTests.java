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
 * The tests a Condition&apos;s Custom field test takes on a field of one type, each with theoperators it takes there; an empty list is a test the type does not take
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class CustomFieldConditionTests implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link CustomFieldConditionTests} and sets the default values.
     */
    public CustomFieldConditionTests() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link CustomFieldConditionTests}
     */
    @jakarta.annotation.Nonnull
    public static CustomFieldConditionTests createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new CustomFieldConditionTests();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("moment", (n) -> { this.setMoment(n.getCollectionOfEnumValues(MomentOperator::forValue)); });
        deserializerMap.put("number", (n) -> { this.setNumber(n.getCollectionOfEnumValues(NumberOperator::forValue)); });
        deserializerMap.put("presence", (n) -> { this.setPresence(n.getCollectionOfEnumValues(PresenceOperator::forValue)); });
        deserializerMap.put("text", (n) -> { this.setText(n.getCollectionOfEnumValues(TextOperator::forValue)); });
        deserializerMap.put("withinLast", (n) -> { this.setWithinLast(n.getBooleanValue()); });
        return deserializerMap;
    }
    /**
     * Gets the moment property value. The operators of a moment test
     * @return a {@link java.util.List<MomentOperator>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<MomentOperator> getMoment() {
        return this.backingStore.get("moment");
    }
    /**
     * Gets the number property value. The operators of a number test
     * @return a {@link java.util.List<NumberOperator>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<NumberOperator> getNumber() {
        return this.backingStore.get("number");
    }
    /**
     * Gets the presence property value. The operators of a presence test
     * @return a {@link java.util.List<PresenceOperator>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<PresenceOperator> getPresence() {
        return this.backingStore.get("presence");
    }
    /**
     * Gets the text property value. The operators of a text test
     * @return a {@link java.util.List<TextOperator>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<TextOperator> getText() {
        return this.backingStore.get("text");
    }
    /**
     * Gets the withinLast property value. Whether it takes the test of the last days
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getWithinLast() {
        return this.backingStore.get("withinLast");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeCollectionOfEnumValues("moment", this.getMoment());
        writer.writeCollectionOfEnumValues("number", this.getNumber());
        writer.writeCollectionOfEnumValues("presence", this.getPresence());
        writer.writeCollectionOfEnumValues("text", this.getText());
        writer.writeBooleanValue("withinLast", this.getWithinLast());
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
     * Sets the moment property value. The operators of a moment test
     * @param value Value to set for the moment property.
     */
    public void setMoment(@jakarta.annotation.Nullable final java.util.List<MomentOperator> value) {
        this.backingStore.set("moment", value);
    }
    /**
     * Sets the number property value. The operators of a number test
     * @param value Value to set for the number property.
     */
    public void setNumber(@jakarta.annotation.Nullable final java.util.List<NumberOperator> value) {
        this.backingStore.set("number", value);
    }
    /**
     * Sets the presence property value. The operators of a presence test
     * @param value Value to set for the presence property.
     */
    public void setPresence(@jakarta.annotation.Nullable final java.util.List<PresenceOperator> value) {
        this.backingStore.set("presence", value);
    }
    /**
     * Sets the text property value. The operators of a text test
     * @param value Value to set for the text property.
     */
    public void setText(@jakarta.annotation.Nullable final java.util.List<TextOperator> value) {
        this.backingStore.set("text", value);
    }
    /**
     * Sets the withinLast property value. Whether it takes the test of the last days
     * @param value Value to set for the withinLast property.
     */
    public void setWithinLast(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("withinLast", value);
    }
}

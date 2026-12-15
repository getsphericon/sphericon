package com.sphericon.generated.models;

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
 * SES&apos;s SNS form (`sns`): signed notifications of the one topic your SES events are published to. A signed notification from any other topic is refused
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SesSnsFormInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SesSnsFormInput} and sets the default values.
     */
    public SesSnsFormInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SesSnsFormInput}
     */
    @jakarta.annotation.Nonnull
    public static SesSnsFormInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SesSnsFormInput();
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
        deserializerMap.put("form", (n) -> { this.setForm(n.getEnumValue(SesSnsFormInputForm::forValue)); });
        deserializerMap.put("topic", (n) -> { this.setTopic(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the form property value. The form property
     * @return a {@link SesSnsFormInputForm}
     */
    @jakarta.annotation.Nullable
    public SesSnsFormInputForm getForm() {
        return this.backingStore.get("form");
    }
    /**
     * Gets the topic property value. The SNS topic your SES events are published to
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getTopic() {
        return this.backingStore.get("topic");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("form", this.getForm());
        writer.writeStringValue("topic", this.getTopic());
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
     * Sets the form property value. The form property
     * @param value Value to set for the form property.
     */
    public void setForm(@jakarta.annotation.Nullable final SesSnsFormInputForm value) {
        this.backingStore.set("form", value);
    }
    /**
     * Sets the topic property value. The SNS topic your SES events are published to
     * @param value Value to set for the topic property.
     */
    public void setTopic(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("topic", value);
    }
}

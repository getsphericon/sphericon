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
import java.util.UUID;
/**
 * A Wait for event waits for an open or a click of the message a send Step sent to thisEnrollment (ADR 0124), with the meaning of a Branch&apos;s test of that message (ADR 0122): its firsthuman open or click, whenever it happened, one before the Enrollment reached the Step included. Ittakes `unknown` at once when the message went out untracked or its tracking was withdrawn since(ADR 0120), when the send Step was skipped and when the Enrollment never passed it, and at thetimeout, instead of `timedOut`, when its tracking was withdrawn during the wait. The Step must be asend Step that can come before the Wait for event: an email Step for `opened`, any send Step for`clicked`. A Step it names cannot be removed.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AwaitedMessage implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AwaitedMessage} and sets the default values.
     */
    public AwaitedMessage() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AwaitedMessage}
     */
    @jakarta.annotation.Nonnull
    public static AwaitedMessage createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AwaitedMessage();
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
     * Gets the engagement property value. Whether it waits for an open or a click of the message
     * @return a {@link MessageEngagement}
     */
    @jakarta.annotation.Nullable
    public MessageEngagement getEngagement() {
        return this.backingStore.get("engagement");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("engagement", (n) -> { this.setEngagement(n.getEnumValue(MessageEngagement::forValue)); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(AwaitedMessageKind::forValue)); });
        deserializerMap.put("step", (n) -> { this.setStep(n.getUUIDValue()); });
        return deserializerMap;
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link AwaitedMessageKind}
     */
    @jakarta.annotation.Nullable
    public AwaitedMessageKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the step property value. The send Step&apos;s id
     * @return a {@link UUID}
     */
    @jakarta.annotation.Nullable
    public UUID getStep() {
        return this.backingStore.get("step");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("engagement", this.getEngagement());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeUUIDValue("step", this.getStep());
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
     * Sets the engagement property value. Whether it waits for an open or a click of the message
     * @param value Value to set for the engagement property.
     */
    public void setEngagement(@jakarta.annotation.Nullable final MessageEngagement value) {
        this.backingStore.set("engagement", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final AwaitedMessageKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the step property value. The send Step&apos;s id
     * @param value Value to set for the step property.
     */
    public void setStep(@jakarta.annotation.Nullable final UUID value) {
        this.backingStore.set("step", value);
    }
}

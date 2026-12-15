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
 * A Step that mails chosen Members of the Workspace a Notice about the Contact, from the System sender, in a fixed frame that names the Automation, the Contact and links to the Contact (ADR 0125). It is a Rule&apos;s Notify Action with the Step&apos;s id beside it. The Notice is queued with the Enrollment&apos;s move and delivered off it: an exit right after the Step cannot recall it and a failed delivery never fails the Enrollment. Over the Workspace&apos;s hourly cap, with no Member left or with no System sender, the Step is skipped with `notify_cap`, `no_members` or `no_system_sender`; where the text cannot be rendered with the Contact&apos;s data (it goes past what a render may do), with `render_failed`. The Enrollment goes on in every case.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class NotifyStep implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link NotifyStep} and sets the default values.
     */
    public NotifyStep() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link NotifyStep}
     */
    @jakarta.annotation.Nonnull
    public static NotifyStep createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new NotifyStep();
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
        deserializerMap.put("id", (n) -> { this.setId(n.getUUIDValue()); });
        deserializerMap.put("membershipIds", (n) -> { this.setMembershipIds(n.getCollectionOfPrimitiveValues(String.class)); });
        deserializerMap.put("text", (n) -> { this.setText(n.getStringValue()); });
        deserializerMap.put("type", (n) -> { this.setType(n.getEnumValue(NotifyStepType::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. The Step&apos;s id
     * @return a {@link UUID}
     */
    @jakarta.annotation.Nullable
    public UUID getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the membershipIds property value. The Memberships to mail, one to ten, as saved: one of a Member who left is still listed
     * @return a {@link java.util.List<String>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<String> getMembershipIds() {
        return this.backingStore.get("membershipIds");
    }
    /**
     * Gets the text property value. The author&apos;s text, Liquid in plain text that names the Contact&apos;s fields and `event`
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getText() {
        return this.backingStore.get("text");
    }
    /**
     * Gets the type property value. The type property
     * @return a {@link NotifyStepType}
     */
    @jakarta.annotation.Nullable
    public NotifyStepType getType() {
        return this.backingStore.get("type");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeUUIDValue("id", this.getId());
        writer.writeCollectionOfPrimitiveValues("membershipIds", this.getMembershipIds());
        writer.writeStringValue("text", this.getText());
        writer.writeEnumValue("type", this.getType());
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
     * Sets the id property value. The Step&apos;s id
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final UUID value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the membershipIds property value. The Memberships to mail, one to ten, as saved: one of a Member who left is still listed
     * @param value Value to set for the membershipIds property.
     */
    public void setMembershipIds(@jakarta.annotation.Nullable final java.util.List<String> value) {
        this.backingStore.set("membershipIds", value);
    }
    /**
     * Sets the text property value. The author&apos;s text, Liquid in plain text that names the Contact&apos;s fields and `event`
     * @param value Value to set for the text property.
     */
    public void setText(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("text", value);
    }
    /**
     * Sets the type property value. The type property
     * @param value Value to set for the type property.
     */
    public void setType(@jakarta.annotation.Nullable final NotifyStepType value) {
        this.backingStore.set("type", value);
    }
}

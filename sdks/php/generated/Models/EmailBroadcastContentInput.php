<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * Email's content of a Broadcast (ADR 0078). On create an omitted field takes its default; onupdate an omitted field keeps its value and null clears it.
*/
class EmailBroadcastContentInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EmailBroadcastContentInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EmailBroadcastContentInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EmailBroadcastContentInput {
        return new EmailBroadcastContentInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the channel property value. The Channel the content is for: the Broadcast's own, which an update cannot change
     * @return EmailBroadcastContentInput_channel|null
    */
    public function getChannel(): ?EmailBroadcastContentInput_channel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof EmailBroadcastContentInput_channel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * Gets the doc property value. The message's document of Email blocks (ADR 0218). The server checks it and the style and renders the body from them, the subject and the preview text in the same save; an invalid document or style is a 422 with every reason and nothing is stored. Omitted on update keeps the stored one.
     * @return array<EmailBlock>|null
    */
    public function getDoc(): ?array {
        $val = $this->getBackingStore()->get('doc');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, EmailBlock::class);
            /** @var array<EmailBlock>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'doc'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(EmailBroadcastContentInput_channel::class)),
            'doc' => fn(ParseNode $n) => $o->setDoc($n->getCollectionOfObjectValues([EmailBlock::class, 'createFromDiscriminatorValue'])),
            'fromEmail' => fn(ParseNode $n) => $o->setFromEmail($n->getObjectValue([EmailAddress::class, 'createFromDiscriminatorValue'])),
            'fromName' => fn(ParseNode $n) => $o->setFromName($n->getObjectValue([EmailBroadcastContentInput_fromName::class, 'createFromDiscriminatorValue'])),
            'previewText' => fn(ParseNode $n) => $o->setPreviewText($n->getStringValue()),
            'style' => fn(ParseNode $n) => $o->setStyle($n->getObjectValue([MessageStyleInput::class, 'createFromDiscriminatorValue'])),
            'subject' => fn(ParseNode $n) => $o->setSubject($n->getStringValue()),
        ];
    }

    /**
     * Gets the fromEmail property value. Sender email address: a new value must be on a verified Sending domain of the workspace, or the write is a 422. An unchanged one is not re-checked, so a draft whose domain lost verification stays editable. Null or omitted on create means the integration's default, null on update goes back to it.
     * @return EmailAddress|null
    */
    public function getFromEmail(): ?EmailAddress {
        $val = $this->getBackingStore()->get('fromEmail');
        if (is_null($val) || $val instanceof EmailAddress) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'fromEmail'");
    }

    /**
     * Gets the fromName property value. Sender display name; null or omitted on create means the integration's default, null on update goes back to it
     * @return EmailBroadcastContentInput_fromName|null
    */
    public function getFromName(): ?EmailBroadcastContentInput_fromName {
        $val = $this->getBackingStore()->get('fromName');
        if (is_null($val) || $val instanceof EmailBroadcastContentInput_fromName) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'fromName'");
    }

    /**
     * Gets the previewText property value. The line an inbox shows after the subject; empty for none. Omitted on create is none, on update keeps the stored one.
     * @return string|null
    */
    public function getPreviewText(): ?string {
        $val = $this->getBackingStore()->get('previewText');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'previewText'");
    }

    /**
     * Gets the style property value. The message's style; omitted on create takes the Workspace's Brand kit, on update keeps the stored one
     * @return MessageStyleInput|null
    */
    public function getStyle(): ?MessageStyleInput {
        $val = $this->getBackingStore()->get('style');
        if (is_null($val) || $val instanceof MessageStyleInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'style'");
    }

    /**
     * Gets the subject property value. Email subject line
     * @return string|null
    */
    public function getSubject(): ?string {
        $val = $this->getBackingStore()->get('subject');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'subject'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeCollectionOfObjectValues('doc', $this->getDoc());
        $writer->writeObjectValue('fromEmail', $this->getFromEmail());
        $writer->writeObjectValue('fromName', $this->getFromName());
        $writer->writeStringValue('previewText', $this->getPreviewText());
        $writer->writeObjectValue('style', $this->getStyle());
        $writer->writeStringValue('subject', $this->getSubject());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the channel property value. The Channel the content is for: the Broadcast's own, which an update cannot change
     * @param EmailBroadcastContentInput_channel|null $value Value to set for the channel property.
    */
    public function setChannel(?EmailBroadcastContentInput_channel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the doc property value. The message's document of Email blocks (ADR 0218). The server checks it and the style and renders the body from them, the subject and the preview text in the same save; an invalid document or style is a 422 with every reason and nothing is stored. Omitted on update keeps the stored one.
     * @param array<EmailBlock>|null $value Value to set for the doc property.
    */
    public function setDoc(?array $value): void {
        $this->getBackingStore()->set('doc', $value);
    }

    /**
     * Sets the fromEmail property value. Sender email address: a new value must be on a verified Sending domain of the workspace, or the write is a 422. An unchanged one is not re-checked, so a draft whose domain lost verification stays editable. Null or omitted on create means the integration's default, null on update goes back to it.
     * @param EmailAddress|null $value Value to set for the fromEmail property.
    */
    public function setFromEmail(?EmailAddress $value): void {
        $this->getBackingStore()->set('fromEmail', $value);
    }

    /**
     * Sets the fromName property value. Sender display name; null or omitted on create means the integration's default, null on update goes back to it
     * @param EmailBroadcastContentInput_fromName|null $value Value to set for the fromName property.
    */
    public function setFromName(?EmailBroadcastContentInput_fromName $value): void {
        $this->getBackingStore()->set('fromName', $value);
    }

    /**
     * Sets the previewText property value. The line an inbox shows after the subject; empty for none. Omitted on create is none, on update keeps the stored one.
     * @param string|null $value Value to set for the previewText property.
    */
    public function setPreviewText(?string $value): void {
        $this->getBackingStore()->set('previewText', $value);
    }

    /**
     * Sets the style property value. The message's style; omitted on create takes the Workspace's Brand kit, on update keeps the stored one
     * @param MessageStyleInput|null $value Value to set for the style property.
    */
    public function setStyle(?MessageStyleInput $value): void {
        $this->getBackingStore()->set('style', $value);
    }

    /**
     * Sets the subject property value. Email subject line
     * @param string|null $value Value to set for the subject property.
    */
    public function setSubject(?string $value): void {
        $this->getBackingStore()->set('subject', $value);
    }

}

<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * Email's content of a Broadcast as stored
*/
class EmailBroadcastContent implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EmailBroadcastContent and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EmailBroadcastContent
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EmailBroadcastContent {
        return new EmailBroadcastContent();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the body property value. HTML body with Liquid merge tags: the server's render of `doc` in `style` with `previewText` as its preheader, empty while `doc` is null
     * @return string|null
    */
    public function getBody(): ?string {
        $val = $this->getBackingStore()->get('body');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'body'");
    }

    /**
     * Gets the channel property value. The Channel the content is for
     * @return EmailBroadcastContent_channel|null
    */
    public function getChannel(): ?EmailBroadcastContent_channel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof EmailBroadcastContent_channel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * Gets the doc property value. The message's document of Email blocks the body is rendered from (ADR 0218); null while nothing is written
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
            'body' => fn(ParseNode $n) => $o->setBody($n->getStringValue()),
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(EmailBroadcastContent_channel::class)),
            'doc' => fn(ParseNode $n) => $o->setDoc($n->getCollectionOfObjectValues([EmailBlock::class, 'createFromDiscriminatorValue'])),
            'fromEmail' => fn(ParseNode $n) => $o->setFromEmail($n->getObjectValue([EmailAddress::class, 'createFromDiscriminatorValue'])),
            'fromName' => fn(ParseNode $n) => $o->setFromName($n->getObjectValue([EmailBroadcastContent_fromName::class, 'createFromDiscriminatorValue'])),
            'previewText' => fn(ParseNode $n) => $o->setPreviewText($n->getStringValue()),
            'style' => fn(ParseNode $n) => $o->setStyle($n->getObjectValue([MessageStyle::class, 'createFromDiscriminatorValue'])),
            'subject' => fn(ParseNode $n) => $o->setSubject($n->getStringValue()),
        ];
    }

    /**
     * Gets the fromEmail property value. Sender email address (defaults to the integration's)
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
     * Gets the fromName property value. Sender display name (defaults to the integration's)
     * @return EmailBroadcastContent_fromName|null
    */
    public function getFromName(): ?EmailBroadcastContent_fromName {
        $val = $this->getBackingStore()->get('fromName');
        if (is_null($val) || $val instanceof EmailBroadcastContent_fromName) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'fromName'");
    }

    /**
     * Gets the previewText property value. The line an inbox shows after the subject; empty for none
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
     * Gets the style property value. The message's style, copied from the Brand kit when the broadcast was made
     * @return MessageStyle|null
    */
    public function getStyle(): ?MessageStyle {
        $val = $this->getBackingStore()->get('style');
        if (is_null($val) || $val instanceof MessageStyle) {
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
        $writer->writeStringValue('body', $this->getBody());
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeCollectionOfObjectValues('doc', $this->getDoc());
        $writer->writeObjectValue('fromEmail', $this->getFromEmail());
        $writer->writeObjectValue('fromName', $this->getFromName());
        $writer->writeStringValue('previewText', $this->getPreviewText());
        $writer->writeObjectValue('style', $this->getStyle());
        $writer->writeStringValue('subject', $this->getSubject());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the body property value. HTML body with Liquid merge tags: the server's render of `doc` in `style` with `previewText` as its preheader, empty while `doc` is null
     * @param string|null $value Value to set for the body property.
    */
    public function setBody(?string $value): void {
        $this->getBackingStore()->set('body', $value);
    }

    /**
     * Sets the channel property value. The Channel the content is for
     * @param EmailBroadcastContent_channel|null $value Value to set for the channel property.
    */
    public function setChannel(?EmailBroadcastContent_channel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the doc property value. The message's document of Email blocks the body is rendered from (ADR 0218); null while nothing is written
     * @param array<EmailBlock>|null $value Value to set for the doc property.
    */
    public function setDoc(?array $value): void {
        $this->getBackingStore()->set('doc', $value);
    }

    /**
     * Sets the fromEmail property value. Sender email address (defaults to the integration's)
     * @param EmailAddress|null $value Value to set for the fromEmail property.
    */
    public function setFromEmail(?EmailAddress $value): void {
        $this->getBackingStore()->set('fromEmail', $value);
    }

    /**
     * Sets the fromName property value. Sender display name (defaults to the integration's)
     * @param EmailBroadcastContent_fromName|null $value Value to set for the fromName property.
    */
    public function setFromName(?EmailBroadcastContent_fromName $value): void {
        $this->getBackingStore()->set('fromName', $value);
    }

    /**
     * Sets the previewText property value. The line an inbox shows after the subject; empty for none
     * @param string|null $value Value to set for the previewText property.
    */
    public function setPreviewText(?string $value): void {
        $this->getBackingStore()->set('previewText', $value);
    }

    /**
     * Sets the style property value. The message's style, copied from the Brand kit when the broadcast was made
     * @param MessageStyle|null $value Value to set for the style property.
    */
    public function setStyle(?MessageStyle $value): void {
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
